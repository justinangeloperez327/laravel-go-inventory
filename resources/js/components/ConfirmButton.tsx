import { router } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { Button } from '@/components/ui';

// ConfirmButton asks before sending a request that changes data, then disables itself while it runs.
export default function ConfirmButton({
    href,
    method = 'post',
    confirm,
    variant = 'secondary',
    children,
}: {
    href: string;
    method?: 'post' | 'delete';
    confirm: string;
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
    children: ReactNode;
}) {
    const [processing, setProcessing] = useState(false);

    function submit() {
        if (!window.confirm(confirm)) {
            return;
        }

        router.visit(href, {
            method,
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
        });
    }

    return (
        <Button variant={variant} onClick={submit} disabled={processing}>
            {children}
        </Button>
    );
}
