package config

import (
	"context"
	"database/sql"
	"fmt"
)

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS drivers (
		id BIGSERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		points BIGINT NOT NULL DEFAULT 0 CHECK (points >= 0),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE TABLE IF NOT EXISTS bundles (
		id BIGSERIAL PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		price_points BIGINT NOT NULL CHECK (price_points >= 0),
		stock BIGINT NOT NULL CHECK (stock >= 0),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE TABLE IF NOT EXISTS bundle_items (
		id BIGSERIAL PRIMARY KEY,
		bundle_id BIGINT NOT NULL REFERENCES bundles(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		category TEXT NOT NULL CHECK (category IN ('voucher', 'token')),
		amount BIGINT NOT NULL CHECK (amount >= 0),
		stock BIGINT NOT NULL CHECK (stock >= 0)
	)`,
	`CREATE TABLE IF NOT EXISTS driver_inventory (
		id BIGSERIAL PRIMARY KEY,
		driver_id BIGINT NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
		bundle_id BIGINT NOT NULL REFERENCES bundles(id),
		item_name TEXT NOT NULL,
		category TEXT NOT NULL CHECK (category IN ('voucher', 'token')),
		amount BIGINT NOT NULL CHECK (amount >= 0),
		is_used BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		used_at TIMESTAMPTZ
	)`,
	`CREATE INDEX IF NOT EXISTS idx_driver_inventory_driver_active
		ON driver_inventory (driver_id, is_used, category)`,
	`CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		order_number TEXT NOT NULL UNIQUE,
		driver_id BIGINT NOT NULL REFERENCES drivers(id) ON DELETE RESTRICT,
		driver_name TEXT NOT NULL,
		status TEXT NOT NULL,
		waybill TEXT NOT NULL UNIQUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_orders_driver_created
		ON orders (driver_id, created_at DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_bundle_items_bundle_stock
		ON bundle_items (bundle_id, stock)`,
	`CREATE INDEX IF NOT EXISTS idx_bundles_stock
		ON bundles (stock)`,
}

var seedStatements = []string{
	`INSERT INTO bundles (name, price_points, stock) VALUES
		('Paket A', 2000, 10),
		('Paket B', 4000, 10),
		('Paket C', 7000, 10)
		ON CONFLICT (name) DO NOTHING`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Voucher Indomaret', 'voucher', 50000, stock
		FROM bundles
		WHERE name = 'Paket A'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Voucher Indomaret'
			AND category = 'voucher'
			AND amount = 50000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Token PLN', 'token', 100000, stock
		FROM bundles
		WHERE name = 'Paket A'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Token PLN'
			AND category = 'token'
			AND amount = 100000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Voucher OVO', 'voucher', 50000, stock
		FROM bundles
		WHERE name = 'Paket B'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Voucher OVO'
			AND category = 'voucher'
			AND amount = 50000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Token STEAM', 'token', 50000, stock
		FROM bundles
		WHERE name = 'Paket B'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Token STEAM'
			AND category = 'token'
			AND amount = 50000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Voucher Indomaret', 'voucher', 100000, stock
		FROM bundles
		WHERE name = 'Paket C'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Voucher Indomaret'
			AND category = 'voucher'
			AND amount = 100000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Token PLN', 'token', 100000, stock
		FROM bundles
		WHERE name = 'Paket C'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Token PLN'
			AND category = 'token'
			AND amount = 100000
		)`,
	`INSERT INTO bundle_items (bundle_id, name, category, amount, stock)
		SELECT id, 'Voucher BPJS', 'voucher', 100000, stock
		FROM bundles
		WHERE name = 'Paket C'
		AND NOT EXISTS (
			SELECT 1 FROM bundle_items
			WHERE bundle_id = bundles.id
			AND name = 'Voucher BPJS'
			AND category = 'voucher'
			AND amount = 100000
		)`,
}

func BootstrapDatabase(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, stmt := range schemaStatements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("bootstrap schema: %w", err)
		}
	}

	for _, stmt := range seedStatements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("bootstrap seed: %w", err)
		}
	}

	return tx.Commit()
}
