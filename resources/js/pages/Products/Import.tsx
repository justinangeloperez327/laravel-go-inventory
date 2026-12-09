import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

export default function Import({ columns }: { columns: string[] }) {
    return (
        <AppLayout title="Import products">
            <PageHeader title="Import products" description="Create or update products in bulk from a CSV file." />
            <div className="grid max-w-4xl gap-6 lg:grid-cols-2">
                <Card>
                    <Form action="/products/import" method="post" className="flex flex-col gap-4 p-4">
                        {({ errors, processing, progress }) => (
                            <>
                                <Field label="CSV file" htmlFor="file" error={errors.file} hint="Up to 5 MB.">
                                    <Input
                                        id="file"
                                        name="file"
                                        type="file"
                                        accept=".csv,text/csv"
                                        required
                                        invalid={!!errors.file}
                                    />
                                </Field>
                                {progress && <progress value={progress.percentage} max="100" className="w-full" />}
                                <FormActions>
                                    <LinkButton href="/products" variant="secondary">
                                        Cancel
                                    </LinkButton>
                                    <Button type="submit" disabled={processing}>
                                        Import products
                                    </Button>
                                </FormActions>
                            </>
                        )}
                    </Form>
                </Card>
                <Card title="File format">
                    <div className="flex flex-col gap-3 p-4 text-sm text-zinc-600">
                        <p>The first row must name the columns. These columns are recognized:</p>
                        <code className="block rounded bg-zinc-100 p-2 font-mono text-xs break-all text-zinc-800">
                            {columns.join(',')}
                        </code>
                        <ul className="list-disc space-y-1 pl-5">
                            <li>
                                <strong>sku</strong>, <strong>name</strong>, and <strong>unit</strong> are required.
                                Other columns are optional.
                            </li>
                            <li>Rows with an existing SKU update that product; new SKUs create products.</li>
                            <li>Unknown categories and units are created automatically.</li>
                            <li>The import runs in the background. Its summary appears in the activity log.</li>
                        </ul>
                    </div>
                </Card>
            </div>
        </AppLayout>
    );
}
