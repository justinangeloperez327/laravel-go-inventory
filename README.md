# Laravel Go Inventory

**Know what you have, where it is, and when to reorder.**

Laravel Go Inventory is a free, open-source web app for small businesses that keep stock in one or more locations. Track products across warehouses, record every item that comes in or goes out, order from suppliers, and get an email when something runs low.

Built by [Justin Angelo Perez](https://github.com/justinangeloperez327) with [Laravel for Go](https://laravel.com/go/docs) and React.

---

## Contents

- [Features](#features)
- [Who can do what](#who-can-do-what)
- [Try it on your computer](#try-it-on-your-computer)
- [How to use it](#how-to-use-it)
- [Importing products from a spreadsheet](#importing-products-from-a-spreadsheet)
- [Sending real email](#sending-real-email)
- [Running it for your business](#running-it-for-your-business)
- [Troubleshooting](#troubleshooting)
- [For developers](#for-developers)
- [License](#license)

## Features

- **Products and catalog**: SKUs, barcodes, cost and sale prices, categories, units (pieces, boxes, and so on), and suppliers.
- **Several warehouses**: see how much of each product sits in each location.
- **Stock in and out**: record deliveries, sales or usage, and stocktake corrections. Every change is kept in a history with the balance after it, and stock can never go below zero.
- **Transfers**: move stock between warehouses in one step.
- **Purchase orders**: draft an order, mark it as sent to the supplier, and receive it into a warehouse with one click.
- **Low-stock alerts**: set a reorder level per product. The dashboard lists anything at or below it, and managers get a daily email.
- **Spreadsheets**: import products from a CSV file, and export products or stock levels to CSV.
- **Activity log**: see who changed what, and when.
- **Works on phones**: every page adapts to small screens.

## Who can do what

Every user has one of three roles:

| Role | What they can do |
| --- | --- |
| **Staff** | View products, stock, and purchase orders. Receive, issue, and transfer stock. Receive purchase orders. |
| **Manager** | Everything staff can do, plus: manage products, categories, units, suppliers, and warehouses; create and place purchase orders; correct stock counts; import products; read the activity log. |
| **Admin** | Everything managers can do, plus: add, edit, and remove users. |

## Try it on your computer

### What you need

- [Go](https://go.dev/dl/) 1.27 or later. With Go 1.21 or later installed, the right version downloads automatically the first time you run a command.
- [Node.js](https://nodejs.org/) 22.18 or later (or 24.11 or later).
- [Git](https://git-scm.com/).

No database server is needed: the app stores its data in a single file.

### Install and start

```bash
git clone https://github.com/justinangeloperez327/laravel-go-inventory.git
cd laravel-go-inventory
cp .env.example .env
go run . key:generate
go run . migrate --seed
npm install
npm run dev
```

What these do:

1. Download the app and create your settings file (`.env`).
2. `key:generate` creates the secret key that protects sessions and passwords.
3. `migrate --seed` creates the database and fills it with sample data.
4. `npm install` downloads the frontend tools, and `npm run dev` starts the app.

Then open **http://localhost:8000** in your browser. To stop the app, press `Ctrl+C` in the terminal.

### Sign in

The sample data includes one account for each role. Every account's password is `password`:

| Email | Role |
| --- | --- |
| admin@example.com | Admin |
| manager@example.com | Manager |
| staff@example.com | Staff |

Sign in as each one to see how the menus change. To reset everything to the sample data, run:

```bash
go run . migrate:fresh --seed
```

## How to use it

A typical way to set up and run your stock:

1. **Describe what you stock.** As a manager, open **Catalog** and add your units (for example "Pieces, pcs"), categories, and suppliers. Then open **Warehouses** and add each location you keep stock in.
2. **Add your products.** Open **Products → New product**, or import them all at once from a spreadsheet (see [below](#importing-products-from-a-spreadsheet)). Give each product a **reorder level**: when its total stock drops to that number, it counts as low. Use 0 to turn alerts off for a product.
3. **Record your opening stock.** Open **Stock movements → Record movement**, choose **Receipt**, and enter how many of each product are in each warehouse.
4. **Record everyday changes.**
   - **Receipt**: stock arrives, such as a delivery or a customer return.
   - **Issue**: stock leaves, such as a sale, internal use, or a damaged item.
   - **Transfer**: stock moves from one warehouse to another.
   - **Adjustment** (managers only): correct the count after a stocktake. Enter a negative number to reduce stock.

   A product's page has **Receive**, **Issue**, and **Transfer** buttons that fill in the product for you.
5. **Reorder from suppliers.** Open **Purchase orders → New purchase order**, pick the supplier and the warehouse to deliver to, and add lines.
   - A new order starts as a **draft**, which you can still edit or delete.
   - **Mark as ordered** once you've sent it to the supplier. From then on it can't be edited, only received or cancelled.
   - When the goods arrive, **Receive all** adds every line to the warehouse's stock and updates each product's cost price.
6. **Keep an eye on things.** The **Dashboard** shows total stock value, products running low, and the latest movements. The **Activity log** lists every change with who made it.

Some things are protected so your history stays accurate:

- A product, unit, supplier, or warehouse that is already in use can't be deleted. For a product you no longer sell, untick **Active** instead.
- You can't issue or transfer more than a warehouse holds.
- Received and cancelled purchase orders can't be changed.

### Adding your team

Sign in as an admin and open **Users → New user**. Choose a role, and give the person a temporary password to change under **Settings → Password**.

## Importing products from a spreadsheet

Managers can create or update many products at once from **Products → Import CSV**. Save your spreadsheet as a **CSV** file whose first row names the columns:

| Column | Required | Notes |
| --- | --- | --- |
| `sku` | Yes | Your product code. A row with an existing SKU updates that product, and a new SKU creates one. |
| `name` | Yes | |
| `unit` | Yes | A unit's name or abbreviation, like `pcs`. Unknown units are created. |
| `category` | No | Unknown categories are created. |
| `barcode` | No | Must be unique. |
| `cost_price` | No | For example `12.50`. |
| `sale_price` | No | For example `19.99`. |
| `reorder_level` | No | A whole number. |
| `active` | No | `yes` or `no` (also `true`/`false`, `1`/`0`). New products are active unless you say otherwise. |

Example:

```csv
sku,name,unit,category,cost_price,sale_price,reorder_level,active
KB-100,Wireless keyboard,pcs,Electronics,18.50,34.99,15,yes
PP-A4,A4 printer paper,box,Office supplies,21.00,29.50,10,yes
```

- When you update an existing product, any optional cell you leave blank keeps its current value.
- Rows with a problem are skipped, and the others are still imported.
- The import runs in the background. When it finishes, the **Activity log** shows how many products were created, updated, and skipped.
- The file from **Products → Export CSV** uses the same columns, so you can export, edit, and import it again. Its extra `on_hand` column is ignored on import.

## Sending real email

The app sends two kinds of email: password-reset links and the daily low-stock alert. Out of the box, emails are **not sent**. They're written to the app's log in the terminal instead, which is handy for trying things out.

To deliver real email, choose a provider in `.env`:

- **[Resend](https://resend.com)**:

  ```ini
  MAIL_MAILER=resend
  RESEND_API_KEY=your-api-key
  MAIL_FROM_ADDRESS=inventory@yourdomain.com
  ```

- **Amazon SES**: set `MAIL_MAILER=ses`, plus `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_DEFAULT_REGION`.

Other providers, including plain SMTP, aren't built in.

The low-stock alert goes to every admin and manager each day at **07:00 UTC**, and only when at least one active product is at or below its reorder level.

## Running it for your business

The app compiles to a single program. To run it on a server:

1. **Build** the frontend and the program. To build for a different system, such as a Linux server from a Mac, put `GOOS=linux GOARCH=amd64` in front of `go build`.

   ```bash
   npm ci
   npm run build
   go build -o app .
   ```

2. **Copy to your server** the `app` program, the `public/` folder, and the `storage/` folder, all in the same directory.

3. **Create a `.env` file** next to them with at least:

   ```ini
   APP_NAME="Inventory"
   APP_ENV=production
   APP_DEBUG=false
   APP_KEY=        # paste the output of: ./app key:generate --show
   APP_URL=https://inventory.yourdomain.com
   DATABASE_URL=sqlite:storage/database.sqlite
   SERVER_HOST=0.0.0.0
   SERVER_PORT=8000
   ```

   Add your [email settings](#sending-real-email) too. To use PostgreSQL instead of SQLite, set `DATABASE_URL=postgres://user:password@host:5432/inventory`.

4. **Create the database**: `./app migrate --force`

5. **Keep three things running.** Run the first two under a process manager such as systemd, so they restart automatically:
   - `./app`: the web server.
   - `./app queue:work`: background work, such as imports and password-reset emails.
   - The scheduler, for the daily low-stock alert. Add this cron entry:

     ```cron
     * * * * * cd /path/to/app && ./app schedule:run >> /dev/null 2>&1
     ```

6. **Put HTTPS in front of it.** Use a reverse proxy such as Caddy or Nginx.

### Your first admin account

There's no public sign-up page, so users are added by an admin. On a new installation, the only way to create the first admin is the sample data:

1. Run `./app db:seed --force`. This creates the three sample accounts and a few sample products.
2. Sign in as `admin@example.com` with the password `password`.
3. Create your own admin under **Users**, sign in as yourself, and delete the three sample accounts.
4. Mark the sample products inactive. They have stock history, so they can't be deleted.

**Never leave the sample accounts in place on a server that others can reach.** Their password is public.

### Updating to a new version

Download the new code, rebuild it (step 1), and replace the files on your server. Then run `./app migrate --force` and restart the web server and queue worker.

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `go: go.mod requires go >= 1.27` | Install Go 1.27 or later, or make sure the `GOTOOLCHAIN` environment variable isn't set to `local`. |
| The page loads without styles, or shows a Vite error | Check that `npm run dev` is still running, or run `npm run build`. |
| An import never appears in the activity log | Background work isn't running. `npm run dev` starts it locally, and on a server you need `./app queue:work`. |
| Password-reset emails never arrive | By default emails go to the log, not to inboxes. See [Sending real email](#sending-real-email). |
| "There isn't enough stock in this warehouse" | The warehouse doesn't hold that many. Check the product's page for stock by warehouse. |
| "Too many login attempts" | Wait a minute and try again. |

## For developers

- **Stack**: Go 1.27 with Laravel for Go v0.3.0. The frontend uses Inertia v3, React 19, TypeScript, Tailwind CSS 4, and Vite Plus. SQLite is the default database, and PostgreSQL is supported.
- **Code layout and conventions**: see [AGENTS.md](AGENTS.md). Business rules live in `actions/` and as model hooks in `models/`. Handlers are one package per resource.
- **Checks**:

  ```bash
  go test ./...
  go vet ./...
  npm run types:check
  npm run check
  ```

  Tests use an in-memory database and need no setup.

Bug reports and pull requests are welcome on [GitHub](https://github.com/justinangeloperez327/laravel-go-inventory/issues).

## License

Laravel Go Inventory is free and open-source software, released under the [MIT License](LICENSE). You may use, copy, change, and share it, including for commercial purposes, as long as you keep the copyright and license notice.
