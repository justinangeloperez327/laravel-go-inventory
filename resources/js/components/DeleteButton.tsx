import { router } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui';

export default function DeleteButton({
    href,
    name,
    label = 'Delete',
    variant = 'danger',
}: {
    href: string;
    name: string;
    label?: string;
    variant?: 'danger' | 'ghost' | 'secondary';
}) {
    const [processing, setProcessing] = useState(false);

    function destroy() {
        if (!window.confirm(`Delete ${name}? This can't be undone.`)) {
            return;
        }

        router.delete(href, {
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
        });
    }

    return (
        <Button variant={variant} onClick={destroy} disabled={processing}>
            {label}
        </Button>
    );
}
