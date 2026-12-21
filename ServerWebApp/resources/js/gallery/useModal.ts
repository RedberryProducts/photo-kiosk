import { useEffect, useRef } from 'react';

export function useModal(open: boolean, onClose: () => void) {
    const ref = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) {
            return;
        }
        if (open && !dialog.open) {
            dialog.showModal();
            dialog.scrollTop = 0;
        }
        if (!open && dialog.open) {
            dialog.close();
        }
    }, [open]);

    useEffect(() => {
        const dialog = ref.current;
        const closeUnlessReopened = () => !dialog?.open && onClose();
        const closeOnBackdrop = (event: MouseEvent) => {
            if (dialog && event.target === dialog && outside(dialog, event)) {
                onClose();
            }
        };
        dialog?.addEventListener('close', closeUnlessReopened);
        dialog?.addEventListener('click', closeOnBackdrop);

        return () => {
            dialog?.removeEventListener('close', closeUnlessReopened);
            dialog?.removeEventListener('click', closeOnBackdrop);
        };
    }, [onClose]);

    return ref;
}

function outside(dialog: HTMLDialogElement, event: MouseEvent): boolean {
    const box = dialog.getBoundingClientRect();

    return (
        event.clientX < box.left || event.clientX > box.right || event.clientY < box.top || event.clientY > box.bottom
    );
}
