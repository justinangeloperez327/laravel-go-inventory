import type { MovementType, PurchaseOrderStatus } from '@/types';

const moneyFormat = new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const numberFormat = new Intl.NumberFormat();
const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });

export function money(value: string | number | null | undefined): string {
    return moneyFormat.format(Number(value ?? 0));
}

export function quantity(value: number | null | undefined): string {
    return numberFormat.format(value ?? 0);
}

export function dateTime(value: string | null | undefined): string {
    return value ? dateTimeFormat.format(new Date(value)) : '—';
}

export function date(value: string | null | undefined): string {
    if (!value) {
        return '—';
    }

    const [year, month, day] = value.slice(0, 10).split('-').map(Number);

    return dateFormat.format(new Date(year, month - 1, day));
}

export const movementLabels: Record<MovementType, string> = {
    receipt: 'Receipt',
    issue: 'Issue',
    adjustment: 'Adjustment',
    transfer_in: 'Transfer in',
    transfer_out: 'Transfer out',
};

export const statusLabels: Record<PurchaseOrderStatus, string> = {
    draft: 'Draft',
    ordered: 'Ordered',
    received: 'Received',
    cancelled: 'Cancelled',
};

export function signed(value: number): string {
    return value > 0 ? `+${numberFormat.format(value)}` : numberFormat.format(value);
}

export function plural(count: number, word: string): string {
    return `${numberFormat.format(count)} ${word}${count === 1 ? '' : 's'}`;
}
