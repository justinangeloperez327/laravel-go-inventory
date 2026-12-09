import ConfirmButton from '@/components/ConfirmButton';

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
    return (
        <ConfirmButton href={href} method="delete" confirm={`Delete ${name}? This can't be undone.`} variant={variant}>
            {label}
        </ConfirmButton>
    );
}
