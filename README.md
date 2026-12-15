# Laravel Go Inventory

**Know what you have, where it is, and when to reorder.**

Laravel Go Inventory is a free, open-source web app for small businesses that keep stock in one or more locations. Track products across warehouses, record every item that comes in or goes out, order from suppliers, and see at a glance when something runs low.

Built by [Justin Angelo Perez](https://github.com/justinangeloperez327) with [Laravel for Go](https://laravel.com/go/docs) and React.

---

## Contents

- [Features](#features)
- [Who can do what](#who-can-do-what)
- [Try it on your computer](#try-it-on-your-computer)
- [How to use it](#how-to-use-it)
- [Importing products from a spreadsheet](#importing-products-from-a-spreadsheet)
- [Sending real email](#sending-real-email)
- [Deploying to Vercel](#deploying-to-vercel)
- [Running it on your own server](#running-it-on-your-own-server)
- [Troubleshooting](#troubleshooting)
- [For developers](#for-developers)
- [License](#license)

## Features

- **Products and catalog**: SKUs, barcodes, cost and sale prices, categories, units (pieces, boxes, and so on), and suppliers.
- **Several warehouses**: see how much of each product sits in each location.
- **Stock in and out**: record deliveries, sales or usage, and stocktake corrections. Every change is kept in a history with the balance after it, and stock can never go below zero.
- **Transfers**: move stock between warehouses in one step.
- **Purchase orders**: draft an order, mark it as sent to the supplier, and receive it into a warehouse with one click.
- **Low-stock alerts**: set a reorder level per product. The dashboard and product list flag anything at or below it.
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
- [PostgreSQL](https://www.postgresql.org/download/) 14 or later. If you have [Docker](https://www.docker.com/), this starts one with the database the settings file expects:

  ```bash
  docker run -d --name inventory-db -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=inventory -p 5432:5432 postgres:17
  ```

  Using a PostgreSQL you already have? Create an `inventory` database and change `DATABASE_URL` in `.env` to match.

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
3. `migrate --seed` creates the tables and fills them with sample data.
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
- The import runs as soon as you upload the file. The **Activity log** then shows how many products were created, updated, and skipped.
- Files can be up to 5 MB, or 4.5 MB when the app runs on Vercel.
- The file from **Products → Export CSV** uses the same columns, so you can export, edit, and import it again. Its extra `on_hand` column is ignored on import.

## Sending real email

The app sends password-reset links by email. Out of the box, emails are **not sent**. They're written to the app's log in the terminal instead, which is handy for trying things out.

To deliver real email, choose a provider in `.env`:

- **[Resend](https://resend.com)**:

  ```ini
  MAIL_MAILER=resend
  RESEND_API_KEY=your-api-key
  MAIL_FROM_ADDRESS=inventory@yourdomain.com
  ```

- **Amazon SES**: set `MAIL_MAILER=ses`, plus `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_DEFAULT_REGION`.

Other providers, including plain SMTP, aren't built in.

A daily low-stock email to admins and managers is built in, but it's **turned off for now** because it needs a scheduler running next to the app. The dashboard shows the same list whenever you open it.

## Deploying to Vercel

The app runs on [Vercel](https://vercel.com) as a container. `Dockerfile.vercel` in this repository tells Vercel how to build it, and the data lives in a [Prisma Postgres](https://vercel.com/marketplace/prisma) database. Container support on Vercel is in beta.

1. **Import the repository.** In Vercel, choose **Add New → Project** and pick your copy of this repository. Vercel finds `Dockerfile.vercel` and builds from it, so leave the build settings as they are.
2. **Add the database.** In the project, open **Storage**, add **Prisma Postgres**, and connect it to the project. Check under **Settings → Environment Variables** that `DATABASE_URL` is the connection string that starts with `postgres://`. If the only `postgres://` value is under another name, such as `POSTGRES_URL`, copy it into `DATABASE_URL`. A `prisma+postgres://` address won't work, because this app connects to PostgreSQL directly.
3. **Add the settings.** Under **Settings → Environment Variables**, add:

   | Name | Value |
   | --- | --- |
   | `APP_KEY` | The output of `go run . key:generate --show`. Use a new key, not the one from your own `.env`. |
   | `APP_URL` | Your site's address, such as `https://inventory.yourdomain.com` or `https://your-project.vercel.app`. |
   | `APP_NAME` | Optional. The name shown in the app, `Inventory` by default. |

   Add your [email settings](#sending-real-email) too, so password-reset emails are delivered.
4. **Deploy.** Each time the app starts, it creates or updates the database tables first. Preview deployments work too: the app also accepts the addresses Vercel gives each deployment.
5. **Create your first admin.** From your computer, point the app at the Prisma Postgres database and load the sample data, then follow [Your first admin account](#your-first-admin-account):

   ```bash
   DATABASE_URL='postgres://…your Prisma Postgres connection string…' go run . db:seed --force
   ```

Things to know on Vercel:

- The app stops after a few minutes without visitors, and the first visit after that takes a moment longer while it starts.
- Uploaded files aren't kept. CSV imports aren't affected, because each one is processed and removed during the upload.
- Uploads are limited to 4.5 MB.

## Running it on your own server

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
   DATABASE_URL=postgres://user:password@host:5432/inventory
   QUEUE_CONNECTION=sync
   SERVER_HOST=0.0.0.0
   SERVER_PORT=8000
   ```

   Add your [email settings](#sending-real-email) too.

4. **Create the database tables**: `./app migrate --force`

5. **Run the web server**, `./app`, under a process manager such as systemd, so it restarts automatically.

6. **Put HTTPS in front of it.** Use a reverse proxy such as Caddy or Nginx.

You can also run the same container that Vercel uses on any host that runs Docker:

```bash
docker build -f Dockerfile.vercel -t inventory .
```

It listens on port 80, or on the port in `PORT`, and needs `APP_KEY`, `APP_URL`, and `DATABASE_URL`.

### Your first admin account

There's no public sign-up page, so users are added by an admin. On a new installation, the only way to create the first admin is the sample data:

1. Run `./app db:seed --force`. This creates the three sample accounts and a few sample products.
2. Sign in as `admin@example.com` with the password `password`.
3. Create your own admin under **Users**, sign in as yourself, and delete the three sample accounts.
4. Mark the sample products inactive. They have stock history, so they can't be deleted.

**Never leave the sample accounts in place on a server that others can reach.** Their password is public.

### Updating to a new version

On Vercel, push the new code and Vercel redeploys it. On your own server, download the new code, rebuild it (step 1), replace the files, run `./app migrate --force`, and restart the web server.

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `go: go.mod requires go >= 1.27` | Install Go 1.27 or later, or make sure the `GOTOOLCHAIN` environment variable isn't set to `local`. |
| The page loads without styles, or shows a Vite error | Check that `npm run dev` is still running, or run `npm run build`. |
| `connection refused` or `database "inventory" does not exist` | PostgreSQL isn't running, or `DATABASE_URL` in `.env` doesn't match it. See [What you need](#what-you-need). |
| "The host `…` isn't trusted" | Set `APP_URL` to the address you open the app at. |
| `413` when importing on Vercel | The file is over 4.5 MB. Split it into smaller files. |
| Password-reset emails never arrive | By default emails go to the log, not to inboxes. See [Sending real email](#sending-real-email). |
| "There isn't enough stock in this warehouse" | The warehouse doesn't hold that many. Check the product's page for stock by warehouse. |
| "Too many login attempts" | Wait a minute and try again. |

## For developers

- **Stack**: Go 1.27 with Laravel for Go v0.3.0. The frontend uses Inertia v3, React 19, TypeScript, Tailwind CSS 4, and Vite Plus. The database is PostgreSQL.
- **Code layout and conventions**: see [AGENTS.md](AGENTS.md). Business rules live in `actions/` and as model hooks in `models/`. Handlers are one package per resource.
- **Checks**:

  ```bash
  go test ./...
  go vet ./...
  npm run types:check
  npm run check
  ```

  Tests use the PostgreSQL server in `DATABASE_URL`. They create their own `inventory_test_1`, `inventory_test_2`, … databases, so your data isn't touched.

Bug reports and pull requests are welcome on [GitHub](https://github.com/justinangeloperez327/laravel-go-inventory/issues).

## License

Laravel Go Inventory is free and open-source software, released under the [MIT License](LICENSE). You may use, copy, change, and share it, including for commercial purposes, as long as you keep the copyright and license notice.
