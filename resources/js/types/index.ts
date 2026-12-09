export type Role = 'admin' | 'manager' | 'staff';

export interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
    created_at: string;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    from: number | null;
    to: number | null;
    total: number;
    links: { url: string | null; label: string; active: boolean }[];
}

export interface Category {
    id: number;
    name: string;
    description: string | null;
    products_count?: number;
}

export interface Unit {
    id: number;
    name: string;
    abbreviation: string;
    products_count?: number;
}

export interface Supplier {
    id: number;
    name: string;
    contact_name: string | null;
    email: string | null;
    phone: string | null;
    address: string | null;
    notes: string | null;
    products_count?: number;
    purchase_orders_count?: number;
}

export interface Warehouse {
    id: number;
    code: string;
    name: string;
    address: string | null;
    on_hand?: number | null;
}

export interface Product {
    id: number;
    sku: string;
    barcode: string | null;
    name: string;
    description: string | null;
    category_id: number | null;
    unit_id: number;
    supplier_id: number | null;
    cost_price: string;
    sale_price: string;
    reorder_level: number;
    is_active: boolean;
    category?: Category | null;
    unit?: Unit;
    supplier?: Supplier | null;
    on_hand?: number | null;
}

export interface StockLevel {
    id: number;
    product_id: number;
    warehouse_id: number;
    quantity: number;
    product?: Product;
    warehouse?: Warehouse;
}

export type MovementType = 'receipt' | 'issue' | 'adjustment' | 'transfer_in' | 'transfer_out';

export interface StockMovement {
    id: number;
    product_id: number;
    warehouse_id: number;
    type: MovementType;
    quantity: number;
    balance_after: number;
    reference: string | null;
    note: string | null;
    created_at: string;
    product?: Product;
    warehouse?: Warehouse;
    user?: User | null;
}

export type PurchaseOrderStatus = 'draft' | 'ordered' | 'received' | 'cancelled';

export interface PurchaseOrderItem {
    id: number;
    product_id: number;
    quantity: number;
    unit_cost: string;
    product?: Product;
}

export interface PurchaseOrder {
    id: number;
    number: string | null;
    supplier_id: number;
    warehouse_id: number;
    status: PurchaseOrderStatus;
    expected_on: string | null;
    ordered_at: string | null;
    received_at: string | null;
    notes: string | null;
    created_at: string;
    supplier?: Supplier;
    warehouse?: Warehouse;
    user?: User | null;
    items?: PurchaseOrderItem[];
    items_count?: number;
    total?: string;
}

export interface Activity {
    id: number;
    action: string;
    description: string;
    created_at: string;
    user?: User | null;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            auth: {
                user: User | null;
                can: { manageInventory: boolean; manageUsers: boolean };
            };
        };
        flashDataType: {
            success?: string;
            error?: string;
        };
    }
}
