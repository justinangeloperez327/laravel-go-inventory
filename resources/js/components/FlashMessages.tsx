import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

export default function FlashMessages() {
    const { flash } = usePage();
    const [visible, setVisible] = useState(true);

    useEffect(() => {
        setVisible(true);
        const timer = window.setTimeout(() => setVisible(false), 6000);

        return () => window.clearTimeout(timer);
    }, [flash]);

    const message = flash.error ?? flash.success;
    if (!visible || typeof message !== 'string') {
        return null;
    }

    const isError = typeof flash.error === 'string';

    return (
        <div
            role={isError ? 'alert' : 'status'}
            className={
                'mb-6 flex items-start justify-between gap-4 rounded-md border px-4 py-3 text-sm ' +
                (isError
                    ? 'border-red-200 bg-red-50 text-red-800'
                    : 'border-emerald-200 bg-emerald-50 text-emerald-800')
            }
        >
            <p>{message}</p>
            <button
                type="button"
                onClick={() => setVisible(false)}
                className="text-current/70 hover:text-current"
                aria-label="Dismiss"
            >
                ×
            </button>
        </div>
    );
}
