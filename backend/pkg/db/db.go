package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDb() (*sql.DB, error) {

	var err error
	DB, err = sql.Open("sqlite", "./mock.db")

	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal(err)
		DB.Close()
		return nil, err
	}

	err = initTable()
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	log.Println("db connection is sucessed")

	return DB, nil

}

func initTable() error {

	if err := newTbCustomer(DB); err != nil {
		return err
	}

	if err := newTbCommonCode(DB); err != nil {
		return err
	}

	if err := insertMockData(DB); err != nil {
		return err
	}

	return nil
}

func newTbCustomer(db *sql.DB) error {
	query := `
        CREATE TABLE IF NOT EXISTS customers (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            first_name TEXT NOT NULL,
            last_name TEXT NOT NULL,
            phone_no TEXT,
            email TEXT UNIQUE,
            profile_base64 TEXT,
            birth_date TEXT,
            occupation_id TEXT,
            gender_id TEXT,
            createDate TEXT DEFAULT CURRENT_TIMESTAMP,
            createBy TEXT,
            updateDate TEXT,
            updateBy TEXT
         );
    `

	_, err := db.Exec(query)
	return err
}

func newTbCommonCode(db *sql.DB) error {
	query := `
        CREATE TABLE IF NOT EXISTS CommonCode (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            groupCode TEXT NOT NULL,
            code TEXT NOT NULL,
            description_th TEXT NOT NULL,
            description_en TEXT,
            createDate TEXT DEFAULT CURRENT_TIMESTAMP,
            createBy TEXT,
            updateDate TEXT,
            updateBy TEXT
        );
    `

	_, err := db.Exec(query)
	return err
}

func insertMockData(db *sql.DB) error {
	mockData := []struct {
		GroupCode string
		Code      string
		DescTH    string
		DescEN    string
	}{
		{"GENDER", "M", "ชาย", "Male"},
		{"GENDER", "F", "หญิง", "Female"},
		{"GENDER", "F", "หญิง", "Female"},
		{"OCCPTN", "001", "พนักงานเอกชน", "Company employee"},
		{"OCCPTN", "002", "รับราชการ", "Government official"},
		{"OCCPTN", "003", "รับจ้างอิสระ", "Freelance"},
	}

	query := `
        INSERT INTO CommonCode
            (groupCode, code, description_th, description_en, createBy)
        SELECT ?, ?, ?, ?, 'SYSTEM'
        WHERE NOT EXISTS (
            SELECT 1 FROM CommonCode
            WHERE groupCode = ? AND code = ?
        )
    `

	for _, item := range mockData {
		_, err := db.Exec(
			query,
			item.GroupCode,
			item.Code,
			item.DescTH,
			item.DescEN,
			item.GroupCode,
			item.Code,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
