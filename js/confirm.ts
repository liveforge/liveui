import Swal from 'sweetalert2';

export type ConfirmTone = 'default' | 'primary' | 'destructive' | 'success';

export interface ConfirmOptions {
    title: string;
    text?: string;
    confirmLabel?: string;
    cancelLabel?: string;
    tone?: ConfirmTone;
    /** Does what was confirmed, while the button spins: an error message keeps the alert open with it. */
    run: () => Promise<string | undefined>;
    /** An error can't be retried: the alert then offers only Close. */
    final?: boolean;
}

const confirmClass: Record<ConfirmTone, string> = {
    default: 'lu-swal-button lu-swal-button-primary',
    primary: 'lu-swal-button lu-swal-button-primary',
    success: 'lu-swal-button lu-swal-button-success',
    destructive: 'lu-swal-button lu-swal-button-danger',
};

/** Asks with a SweetAlert, styled as the kit's dialogs, and runs the action on yes. Resolves to whether it was done. */
export async function confirm(o: ConfirmOptions): Promise<boolean> {
    const tone = o.tone ?? 'default';
    const result = await Swal.fire({
        title: o.title,
        text: o.text,
        icon: tone === 'destructive' ? 'warning' : tone === 'success' ? 'success' : 'question',
        // SweetAlert sets the width inline, past any stylesheet.
        width: '26rem',
        showCancelButton: true,
        confirmButtonText: o.confirmLabel ?? 'Confirm',
        cancelButtonText: o.cancelLabel ?? 'Cancel',
        reverseButtons: true,
        focusCancel: tone === 'destructive',
        buttonsStyling: false,
        showLoaderOnConfirm: true,
        allowOutsideClick: () => !Swal.isLoading(),
        allowEscapeKey: () => !Swal.isLoading(),
        customClass: {
            popup: 'lu-swal-popup',
            icon: 'lu-swal-icon',
            title: 'lu-swal-title',
            htmlContainer: 'lu-swal-text',
            actions: 'lu-swal-actions',
            confirmButton: confirmClass[tone],
            cancelButton: 'lu-swal-button lu-swal-button-cancel',
            loader: 'lu-swal-loader',
            validationMessage: 'lu-swal-error',
        },
        preConfirm: async () => {
            const error = await o.run();
            if (error) {
                Swal.showValidationMessage(error);
                // After preConfirm SweetAlert enables its buttons again, so this waits a turn.
                if (o.final) setTimeout(() => Swal.update({ showConfirmButton: false, cancelButtonText: 'Close' }));
                return false;
            }
            return true;
        },
    });
    return result.isConfirmed;
}
