# Laravel Go Inventory

A multi-warehouse inventory management app built by [Justin Angelo Perez](https://github.com/justinangeloperez327) with [Laravel for Go](https://laravel.com/go/docs) and an Inertia + React + TypeScript + Tailwind CSS frontend.

It tracks products across warehouses, records every stock change, manages purchasing from suppliers, and alerts managers when stock runs low.

## Features

- **Accounts and roles**: login with rate limiting, password reset, and profile and password settings. Each user has one of three roles:

  | Role | Can do |
  | --- | --- |
  | Admin | Everything, including managing users |
  | Manager | Manage the catalog, suppliers, and purchase orders; adjust stock; import products; read the activity log |
  | Staff | View stock; receive, issue, and transfer stock; receive purchase orders |

- **Catalog**: products (SKU, barcode, cost and sale price, reorder level, active flag), categories, units of measure, suppliers, and warehouses.
- **Stock**: receipts, issues, adjustments, and transfers between warehouses. Every change is stored as a stock movement with the balance after it, and stock can never go below zero.
- **Purchasing**: purchase orders move from draft to ordered to received, or are cancelled. Receiving books every line into the destination warehouse and updates each product's cost price.
- **Reports**: a dashboard with stock value, low-stock products, and recent movements; CSV export of products and stock levels; and CSV product import, which runs as a queued job.
- **Activity log**: an audit trail of who changed what, recorded in the same database transaction as the change.
- **Low-stock alerts**: a scheduled job emails admins and managers every day at 07:00 with the products at or below their reorder level.

## Tech stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.27, [Laravel for Go](https://laravel.com/go/docs) v0.3.0 |
| Frontend | Inertia v3, React 19, TypeScript, Tailwind CSS 4, Vite Plus |
| Database | SQLite by default; PostgreSQL supported |

## Requirements

- Go 1.27 or later
- Node.js 22 or later

## Getting started

```bash
git clone https://github.com/justinangeloperez327/laravel-go-inventory.git
cd laravel-go-inventory
cp .env.example .env
go run . key:generate
go run . migrate --seed
npm install
npm run dev
```

`npm run dev` starts the web server, a queue worker, and Vite together, and reloads on changes. Open the `APP_URL` from `.env` (by default `http://localhost:8000`).

The seeder creates one account per role. Each has the password `password`:

| Email | Role |
| --- | --- |
| admin@example.com | Admin |
| manager@example.com | Manager |
| staff@example.com | Staff |

To start over with fresh sample data, run `go run . migrate:fresh --seed`.

### Database

The app uses SQLite at `storage/database.sqlite` by default. To use PostgreSQL, set `DATABASE_URL` in `.env`:

```
DATABASE_URL=postgres://user:password@127.0.0.1:5432/inventory
```

### Background work

Product imports and password-reset emails run on the queue, and the low-stock alert runs on the scheduler. `npm run dev` already runs a queue worker. In production, run both alongside the web server:

```bash
./app queue:work
./app schedule:work
```

## Project structure

| Path | Contents |
| --- | --- |
| `actions/` | Business operations: stock movements and transfers, purchase-order lifecycle, CSV import, low-stock alerts, activity logging |
| `access/` | Route middleware for the manager and admin areas |
| `models/` | Models, roles and abilities, delete rules (`guards.go`), and audited models (`audit.go`) |
| `listeners/` | Writes the activity log from model events |
| `handlers/` | One package per resource, with standard actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`) |
| `jobs/`, `commands/` | Queued jobs and the schedule |
| `notifications/`, `resources/views/mails/` | The low-stock email |
| `database/` | Migrations, factories, and seeders |
| `resources/js/` | Inertia pages, layouts, and shared components |
| `tests/feature/` | Feature tests |

## Testing

```bash
go test ./...
go vet ./...
npm run types:check
npm run check
```

Tests run against an in-memory SQLite database, so they need no setup.

## Deployment

Build the frontend and a single binary, then run its migrations:

```bash
npm ci && npm run build
go build -o app .
./app migrate --force
```

Use a production `.env` with its own `APP_KEY` (`./app key:generate --show`) and `APP_ENV=production`. See the [Laravel for Go deployment guide](https://laravel.com/go/docs/deployment) for details.

## License

This project is open-source software licensed under the [MIT License](LICENSE). It is built on the Laravel for Go application skeleton, which is also MIT-licensed.
