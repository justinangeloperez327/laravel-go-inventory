# Inventory

A multi-warehouse inventory app built with [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com` v0.3.0) and an Inertia + React + TypeScript + Tailwind frontend.

## Features

- **Accounts & roles** — login, password reset, profile and password settings. Three roles:
  - **Admin**: everything, including managing users.
  - **Manager**: catalog, suppliers, purchase orders, stock adjustments, imports, activity log.
  - **Staff**: view stock, receive, issue, and transfer stock; receive purchase orders.
- **Catalog** — products (SKU, barcode, prices, reorder level, active flag), categories, units of measure, suppliers.
- **Stock** — per-warehouse stock levels, receipts, issues, adjustments, and transfers between warehouses. Every change is a stock movement with the balance after it, and stock can never go negative.
- **Purchasing** — purchase orders move from draft → ordered → received (or cancelled). Receiving adds every line to the destination warehouse and updates product cost prices.
- **Reports** — dashboard with stock value and low-stock list, CSV export of products and stock levels, CSV product import (runs as a queued job), audit log of changes.
- **Low-stock alerts** — a daily scheduled job (07:00) emails admins and managers a list of products at or below their reorder level.

## Getting started

Requires Go 1.27+ and Node.js.

```bash
cp .env.example .env
go run . key:generate
go run . migrate --seed
npm install
npm run dev
```

`npm run dev` starts the web server, a queue worker, and Vite together. The app uses SQLite (`storage/database.sqlite`) by default; set `DATABASE_URL` to a `postgres://` URL to use PostgreSQL instead.

The seeder creates three accounts, each with the password `password`:

| Email | Role |
| --- | --- |
| admin@example.com | Admin |
| manager@example.com | Manager |
| staff@example.com | Staff |

Product imports and password-reset emails run on the queue, so keep a worker running (`go run . queue:work`). The low-stock alert needs the scheduler (`go run . schedule:work`).

## Tests

```bash
go test ./...
npm run types:check
npm run check
```
