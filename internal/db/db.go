package db

import (
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite" // Pure Go SQLite driver (CGO-free)
)

// Novel represents a tracked series source.
type Novel struct {
	ID        int64
	Title     string
	SourceURL string
}

// Chapter represents an individual entry with raw and translated text.
type Chapter struct {
	ID         int64
	NovelID    int64
	ChapterNum float64 // Using float to handle chapters like "105.5"
	Title      string
	RawContent string
	EngContent string
	IsRead     bool
}

// InitDB initializes the SQLite file, enables WAL mode, and creates tables.
func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}

	// 2026 Best Practices: Enable Write-Ahead Logging for better concurrency
	// and set a busy timeout to prevent locking errors during concurrent scrapes.
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return nil, fmt.Errorf("failed to set pragma: %w", err)
		}
	}

	schema := `
	CREATE TABLE IF NOT EXISTS novels (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		source_url TEXT UNIQUE NOT NULL
	);

	CREATE TABLE IF NOT EXISTS chapters (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		novel_id INTEGER NOT NULL,
		chapter_num REAL NOT NULL,
		title TEXT,
		raw_content TEXT,
		eng_content TEXT,
		is_read INTEGER DEFAULT 0,
		FOREIGN KEY(novel_id) REFERENCES novels(id),
		UNIQUE(novel_id, chapter_num) -- Prevents duplicate scraping of the same chapter
	);`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to apply schema: %w", err)
	}

	return db, nil
}

// AddNovel adds a new source to the tracking list.
func AddNovel(db *sql.DB, title, url string) (int64, error) {
	res, err := db.Exec("INSERT INTO novels (title, source_url) VALUES (?, ?)", title, url)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SaveRawChapter stores the Chinese text from the scraper.
// Uses UPSERT logic: if chapter exists, update the content (in case of scraping errors).
func SaveRawChapter(db *sql.DB, novelID int64, num float64, title, raw string) error {
	query := `
		INSERT INTO chapters (novel_id, chapter_num, title, raw_content)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(novel_id, chapter_num) DO UPDATE SET
		raw_content = excluded.raw_content,
		title = excluded.title;`
	_, err := db.Exec(query, novelID, num, title, raw)
	return err
}

// UpdateTranslation persists the output from Ollama/DeepSeek.
func UpdateTranslation(db *sql.DB, chapterID int64, eng string) error {
	_, err := db.Exec("UPDATE chapters SET eng_content = ? WHERE id = ?", eng, chapterID)
	return err
}

// MarkAsRead flags the chapter as finished for the TUI.
func MarkAsRead(db *sql.DB, chapterID int64) error {
	_, err := db.Exec("UPDATE chapters SET is_read = 1 WHERE id = ?", chapterID)
	return err
}

// GetNovels returns all novels in the library.
func GetNovels(db *sql.DB) ([]Novel, error) {
	rows, err := db.Query("SELECT id, title, source_url FROM novels")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var novels []Novel
	for rows.Next() {
		var n Novel
		if err := rows.Scan(&n.ID, &n.Title, &n.SourceURL); err != nil {
			return nil, err
		}
		novels = append(novels, n)
	}
	return novels, nil
}

// GetPendingTranslations retrieves chapters that need AI processing.
func GetPendingTranslations(db *sql.DB) ([]Chapter, error) {
	query := `SELECT id, novel_id, chapter_num, raw_content 
	          FROM chapters 
	          WHERE eng_content IS NULL OR eng_content = ''`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chapters []Chapter
	for rows.Next() {
		var c Chapter
		if err := rows.Scan(&c.ID, &c.NovelID, &c.ChapterNum, &c.RawContent); err != nil {
			return nil, err
		}
		chapters = append(chapters, c)
	}
	return chapters, nil
}
