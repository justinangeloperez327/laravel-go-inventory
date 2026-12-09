import type { Product, Warehouse } from '@/types';

export function ProductOptions({ products }: { products: Product[] }) {
    return products.map((product) => (
        <option key={product.id} value={product.id}>
            {product.name} ({product.sku})
        </option>
    ));
}

export function WarehouseOptions({ warehouses }: { warehouses: Warehouse[] }) {
    return warehouses.map((warehouse) => (
        <option key={warehouse.id} value={warehouse.id}>
            {warehouse.name}
        </option>
    ));
}
