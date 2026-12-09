import { Badge } from '@/components/ui';
import { statusLabels } from '@/lib/format';
import type { Product, PurchaseOrderStatus } from '@/types';

export function StockBadge({ product }: { product: Product }) {
    const onHand = product.on_hand ?? 0;

    if (!product.is_active) {
        return <Badge>Inactive</Badge>;
    }
    if (onHand <= 0) {
        return <Badge tone="red">Out of stock</Badge>;
    }
    if (product.reorder_level > 0 && onHand <= product.reorder_level) {
        return <Badge tone="amber">Low stock</Badge>;
    }

    return <Badge tone="green">In stock</Badge>;
}

const statusTones = { draft: 'gray', ordered: 'blue', received: 'green', cancelled: 'red' } as const;

export function PurchaseOrderStatusBadge({ status }: { status: PurchaseOrderStatus }) {
    return <Badge tone={statusTones[status]}>{statusLabels[status]}</Badge>;
}
