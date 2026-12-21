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
        dialog?.addEventListener('close', closeUnlessReopened);

        return () => dialog?.removeEventListener('close', closeUnlessReopened);
    }, [onClose]);

    return ref;
}
