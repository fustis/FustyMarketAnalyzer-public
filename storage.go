package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	_ "modernc.org/sqlite"
	"path/filepath"
	"strings"
)

type Storage struct{ db *sql.DB }

func openStorage(dir string) (*Storage, error) {
	db, err := sql.Open("sqlite", filepath.Join(dir, "market.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=10000;
 PRAGMA journal_mode=WAL;
 PRAGMA synchronous=NORMAL;
 CREATE TABLE IF NOT EXISTS options (k TEXT PRIMARY KEY, body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS snapshots (region TEXT NOT NULL, item TEXT NOT NULL, body BLOB NOT NULL, PRIMARY KEY(region,item));
 CREATE TABLE IF NOT EXISTS events(seq INTEGER PRIMARY KEY AUTOINCREMENT, region TEXT NOT NULL, item TEXT NOT NULL, body BLOB NOT NULL);
 CREATE INDEX IF NOT EXISTS event_region ON events(region,seq DESC);
 CREATE INDEX IF NOT EXISTS event_item ON events(region,item,seq DESC);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Storage{db}, nil
}
func (d *Storage) options() (Config, error) {
	c := defaults()
	var b []byte
	err := d.db.QueryRow("SELECT body FROM options WHERE k='config'").Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(b, &c); err != nil || !c.valid() {
		return defaults(), errors.New("не удалось прочесть настройки")
	}
	return c, nil
}
func (d *Storage) setOptions(c Config) error {
	data, _ := json.Marshal(c)
	_, err := d.db.Exec("INSERT OR REPLACE INTO options (k,body) VALUES ('config',?)", data)
	return err
}
func pack(s Snapshot) ([]byte, error) {
	var b bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	if err := json.NewEncoder(writer).Encode(s); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func unpack(b []byte) (s Snapshot, e error) {
	z, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		return
	}
	defer z.Close()
	e = json.NewDecoder(io.LimitReader(z, 64<<20)).Decode(&s)
	return
}
func (d *Storage) one(region, id string) (Snapshot, error) {
	var b []byte
	err := d.db.QueryRow("SELECT body FROM snapshots WHERE region=? AND item=?", region, id).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	return unpack(b)
}
func (d *Storage) all(region string, use func(Snapshot)) error {
	r, err := d.db.Query("SELECT body FROM snapshots WHERE region=?", region)
	if err != nil {
		return err
	}
	defer r.Close()
	for r.Next() {
		var b []byte
		if err = r.Scan(&b); err != nil {
			return err
		}
		s, e := unpack(b)
		if e != nil {
			return e
		}
		use(s)
	}
	return r.Err()
}
func (d *Storage) update(region string, s Snapshot, events []Event) error {
	body, err := pack(s)
	if err != nil {
		return err
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO snapshots(region,item,body) VALUES(?,?,?)", region, s.ID, body); err != nil {
		return err
	}
	for _, e := range events {
		b, _ := json.Marshal(e)
		if _, err = tx.Exec("INSERT INTO events(region,item,body) VALUES(?,?,?)", region, e.ID, b); err != nil {
			return err
		}
	}
	if len(events) > 0 {
		_, err = tx.Exec(`DELETE FROM events WHERE seq <= (SELECT MAX(seq) FROM events) - 10000`)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (d *Storage) checkpoint() error {
	_, err := d.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	return err
}
func (d *Storage) feed(ctx context.Context, region string, allowed map[string]bool, kind string) []Event {
	list := []Event{}
	if len(allowed) == 0 {
		return list
	}
	// Search across the retained journal first. A busy item elsewhere in the
	// market must not hide a matching trade in a smaller stack.
	sqlText := "SELECT seq,body FROM events WHERE region=?"
	params := []any{region}
	single := ""
	for key := range allowed {
		id, _, _ := strings.Cut(key, "|")
		if single == "" {
			single = id
		} else if single != id {
			single = ""
			break
		}
	}
	capPerKey := 25
	if single != "" {
		sqlText += " AND item=?"
		params = append(params, single)
		capPerKey = 150
	}
	rows, err := d.db.QueryContext(ctx, sqlText+" ORDER BY seq DESC LIMIT 10000", params...)
	if err != nil {
		return list
	}
	defer rows.Close()
	seen := map[string]int{}
	for rows.Next() {
		var b []byte
		var e Event
		var seq int64
		if rows.Scan(&seq, &b) != nil || json.Unmarshal(b, &e) != nil || !allowed[e.Key] || kind != "" && e.Kind != kind {
			continue
		}
		e.Seq = seq
		if seen[e.Key] >= capPerKey {
			continue
		}
		seen[e.Key]++
		list = append(list, e)
		if len(list) >= 150 {
			break
		}
	}
	return list
}
