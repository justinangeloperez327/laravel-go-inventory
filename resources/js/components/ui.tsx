import { Link } from '@inertiajs/react';
import type { ComponentProps, ReactNode } from 'react';

function cx(...classes: (string | false | null | undefined)[]): string {
    return classes.filter(Boolean).join(' ');
}

const buttonStyles = {
    primary: 'bg-zinc-900 text-white hover:bg-zinc-700 focus-visible:outline-zinc-900',
    secondary: 'border border-zinc-300 bg-white text-zinc-800 hover:bg-zinc-50 focus-visible:outline-zinc-500',
    danger: 'bg-red-600 text-white hover:bg-red-500 focus-visible:outline-red-600',
    ghost: 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 focus-visible:outline-zinc-500',
};

type Variant = keyof typeof buttonStyles;

const buttonBase =
    'inline-flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-not-allowed disabled:opacity-50';

export function Button({ variant = 'primary', className, ...props }: ComponentProps<'button'> & { variant?: Variant }) {
    return <button type="button" className={cx(buttonBase, buttonStyles[variant], className)} {...props} />;
}

// DownloadButton is a plain link, because Inertia can't follow a file download.
export function DownloadButton({
    variant = 'secondary',
    className,
    ...props
}: ComponentProps<'a'> & { variant?: Variant }) {
    return <a className={cx(buttonBase, buttonStyles[variant], className)} {...props} />;
}

export function LinkButton({
    variant = 'primary',
    className,
    ...props
}: ComponentProps<typeof Link> & { variant?: Variant }) {
    return <Link className={cx(buttonBase, buttonStyles[variant], className)} {...props} />;
}

const controlBase =
    'block w-full rounded-md border bg-white px-3 py-2 text-sm text-zinc-900 shadow-xs placeholder:text-zinc-400 focus:border-zinc-500 focus:ring-2 focus:ring-zinc-200 focus:outline-none disabled:bg-zinc-50';

export function Field({
    label,
    htmlFor,
    error,
    hint,
    className,
    children,
}: {
    label: string;
    htmlFor: string;
    error?: string;
    hint?: ReactNode;
    className?: string;
    children: ReactNode;
}) {
    return (
        <div className={cx('flex flex-col gap-1.5', className)}>
            <label htmlFor={htmlFor} className="text-sm font-medium text-zinc-800">
                {label}
            </label>
            {children}
            {hint && !error && <p className="text-xs text-zinc-500">{hint}</p>}
            {error && (
                <p id={`${htmlFor}-error`} className="text-xs text-red-600">
                    {error}
                </p>
            )}
        </div>
    );
}

export function Input({ className, invalid, ...props }: ComponentProps<'input'> & { invalid?: boolean }) {
    return (
        <input
            className={cx(controlBase, invalid ? 'border-red-400' : 'border-zinc-300', className)}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid && props.id ? `${props.id}-error` : undefined}
            {...props}
        />
    );
}

export function Textarea({ className, invalid, ...props }: ComponentProps<'textarea'> & { invalid?: boolean }) {
    return (
        <textarea
            rows={3}
            className={cx(controlBase, invalid ? 'border-red-400' : 'border-zinc-300', className)}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid && props.id ? `${props.id}-error` : undefined}
            {...props}
        />
    );
}

export function Select({ className, invalid, ...props }: ComponentProps<'select'> & { invalid?: boolean }) {
    return (
        <select
            className={cx(controlBase, 'pr-8', invalid ? 'border-red-400' : 'border-zinc-300', className)}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid && props.id ? `${props.id}-error` : undefined}
            {...props}
        />
    );
}

export function Card({
    title,
    actions,
    className,
    children,
}: {
    title?: string;
    actions?: ReactNode;
    className?: string;
    children: ReactNode;
}) {
    return (
        <section className={cx('rounded-lg border border-zinc-200 bg-white', className)}>
            {(title || actions) && (
                <header className="flex items-center justify-between gap-4 border-b border-zinc-200 px-4 py-3">
                    {title && <h2 className="text-sm font-semibold text-zinc-900">{title}</h2>}
                    {actions}
                </header>
            )}
            {children}
        </section>
    );
}

const badgeStyles = {
    gray: 'bg-zinc-100 text-zinc-700',
    green: 'bg-emerald-50 text-emerald-700',
    amber: 'bg-amber-50 text-amber-800',
    red: 'bg-red-50 text-red-700',
    blue: 'bg-sky-50 text-sky-700',
};

export function Badge({ tone = 'gray', children }: { tone?: keyof typeof badgeStyles; children: ReactNode }) {
    return (
        <span
            className={cx('inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium', badgeStyles[tone])}
        >
            {children}
        </span>
    );
}

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
}) {
    return (
        <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div>
                <h1 className="text-xl font-semibold text-zinc-900">{title}</h1>
                {description && <p className="mt-1 text-sm text-zinc-500">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </div>
    );
}

export function EmptyState({
    title,
    description,
    action,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center gap-2 px-6 py-12 text-center">
            <p className="text-sm font-medium text-zinc-900">{title}</p>
            {description && <p className="max-w-sm text-sm text-zinc-500">{description}</p>}
            {action && <div className="mt-2">{action}</div>}
        </div>
    );
}

export function Table({ children }: { children: ReactNode }) {
    return (
        <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-zinc-200 text-sm">{children}</table>
        </div>
    );
}

export function Th({ className, children }: { className?: string; children?: ReactNode }) {
    return (
        <th
            scope="col"
            className={cx('px-4 py-2.5 text-left text-xs font-medium tracking-wide text-zinc-500 uppercase', className)}
        >
            {children}
        </th>
    );
}

export function Td({ className, children, colSpan }: { className?: string; children?: ReactNode; colSpan?: number }) {
    return (
        <td colSpan={colSpan} className={cx('px-4 py-3 whitespace-nowrap text-zinc-700', className)}>
            {children}
        </td>
    );
}

export function FormActions({ children }: { children: ReactNode }) {
    return <div className="flex items-center justify-end gap-2 border-t border-zinc-200 pt-4">{children}</div>;
}
