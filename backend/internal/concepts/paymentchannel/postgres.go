package paymentchannel

import (
	"database/sql"
	"fmt"
	"strings"

	"belio/internal/id"
)

// NewWithDB memakai tabel "PaymentChannel" dan "PaymentSelection" (migrasi 202612120002_payment_channels.sql).
func NewWithDB(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, fmt.Errorf("paymentchannel: koneksi nil")
	}
	s := New()
	s.db = db
	return s, nil
}

func (s *Store) replaceDB(seller string, in []Input) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi kanal pembayaran: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM "PaymentChannel" WHERE "sellerId" = $1`, seller); err != nil {
		return fmt.Errorf("hapus kanal lama: %w", err)
	}
	for _, c := range in {
		if _, err := tx.Exec(`INSERT INTO "PaymentChannel" ("id","sellerId","method","provider","accountName","accountNo") VALUES ($1,$2,$3,$4,$5,$6)`,
			id.New(), seller, c.Method, c.Provider, strings.TrimSpace(c.AccountName), strings.TrimSpace(c.AccountNo)); err != nil {
			return fmt.Errorf("simpan kanal: %w", err)
		}
	}
	return tx.Commit()
}

func (s *Store) listDB(seller string) ([]Channel, error) {
	rows, err := s.db.Query(`SELECT "id","sellerId","method","provider","accountName","accountNo" FROM "PaymentChannel" WHERE "sellerId" = $1 ORDER BY "method","provider"`, seller)
	if err != nil {
		return nil, fmt.Errorf("baca kanal pembayaran: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Channel{}
	for rows.Next() {
		var c Channel
		if err := rows.Scan(&c.ID, &c.Seller, &c.Method, &c.Provider, &c.AccountName, &c.AccountNo); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) selectDB(orderID, provider string) error {
	if _, err := s.db.Exec(`INSERT INTO "PaymentSelection" ("orderId","provider") VALUES ($1,$2) ON CONFLICT ("orderId") DO UPDATE SET "provider" = EXCLUDED."provider"`, orderID, provider); err != nil {
		return fmt.Errorf("simpan penyedia pembayaran: %w", err)
	}
	return nil
}

func (s *Store) providersDB(orderIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(orderIDs) == 0 {
		return out, nil
	}
	ph := make([]string, len(orderIDs))
	args := make([]any, len(orderIDs))
	for i, o := range orderIDs {
		ph[i] = fmt.Sprintf("$%d", i+1)
		args[i] = o
	}
	rows, err := s.db.Query(`SELECT "orderId","provider" FROM "PaymentSelection" WHERE "orderId" IN (`+strings.Join(ph, ",")+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("baca penyedia pembayaran: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var o, p string
		if err := rows.Scan(&o, &p); err != nil {
			return nil, err
		}
		out[o] = p
	}
	return out, rows.Err()
}
