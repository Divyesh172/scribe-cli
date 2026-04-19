package main

import (
	"fmt"
	"log"

	"scribe-cli/internal/db"
	"scribe-cli/internal/scraper"
	"scribe-cli/internal/translator"
)

func main() {
	// 1. Initialize the SQLite database
	database, err := db.InitDB("./scribe.db")
	if err != nil {
		log.Fatal("[-] Database Initialization Failed: ", err)
	}
	defer database.Close()

	// 2. Setup your target
	// Note: We use the URL you just successfully tested
	testURL := "https://www.69shuba.com/txt/48273/32028706"
	novelTitle := "Test Novel: Mysterious Journey"

	// 3. Register the novel in the DB
	novelID, err := db.AddNovel(database, novelTitle, testURL)
	if err != nil {
		// If it already exists, we find the ID by looking it up
		fmt.Println("[!] Novel already in database, continuing...")
		novels, _ := db.GetNovels(database)
		for _, n := range novels {
			if n.SourceURL == testURL {
				novelID = n.ID
			}
		}
	}

	// 4. Scrape the Raw Chinese Content
	fmt.Printf("[+] Starting scrape: %s\n", testURL)
	cfg := scraper.PlatformConfig{
		TitleSelector:    "h1.headline",
		ContentSelector:  ".txtnav",
		NextPageSelector: "a:contains('下一章')",
	}

	scraped, err := scraper.FetchChapter(testURL, cfg)
	if err != nil {
		log.Fatal("[-] Scrape Failed: ", err)
	}

	// 5. Save Raw Chapter to DB
	// We use 1.0 as a placeholder chapter number for this test
	err = db.SaveRawChapter(database, novelID, 1.0, scraped.Title, scraped.RawContent)
	if err != nil {
		log.Fatal("[-] Failed to save raw chapter: ", err)
	}
	fmt.Println("[+] Raw Chinese content secured in SQLite.")

	// 6. Fetch the Chapter ID for the translation update
	// We look for pending translations (chapters with empty eng_content)
	pending, err := db.GetPendingTranslations(database)
	if err != nil || len(pending) == 0 {
		log.Fatal("[-] No pending translations found in DB.")
	}
	targetChapter := pending[0]

	// 7. Execute the Translation Pipeline
	fmt.Println("[+] Triggering Local LLM (Qwen 2.5)...")
	fmt.Println("[!] This will consume high CPU/GPU resources. Stand by.")
	
	englishText, err := translator.TranslateText(targetChapter.RawContent)
	if err != nil {
		log.Fatal("[-] Translation Engine Error: ", err)
	}

	// 8. Persist the final English translation
	err = db.UpdateTranslation(database, targetChapter.ID, englishText)
	if err != nil {
		log.Fatal("[-] Failed to save translation to DB: ", err)
	}

	// 9. Final Output
	fmt.Println("\n==========================================")
	fmt.Println("SUCCESS: Chapter Processed")
	fmt.Printf("Title: %s\n", scraped.Title)
	fmt.Println("------------------------------------------")
	fmt.Println("ENGLISH PREVIEW:")
	// Display the first 500 characters of the translation
	if len(englishText) > 500 {
		fmt.Println(englishText[:500] + "...")
	} else {
		fmt.Println(englishText)
	}
	fmt.Println("==========================================")
	fmt.Printf("Next Chapter Link Found: %s\n", scraped.NextURL)
}
