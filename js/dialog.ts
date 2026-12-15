// The browser side of the Dialog component (liveui/dialog): opens
// the native <dialog> as a modal and, on Escape, a [data-close] button or a
// click outside, calls close, which sets its open State false; the server
// then stops rendering it.

/** A dialog stays open while something in it works (a form posting). */
const working = (dialog: HTMLDialogElement) => dialog.querySelector('form[aria-busy="true"]') !== null;

export function openDialog(dialog: HTMLDialogElement, close: () => void): void {
    // Its title, a slot, names it.
    if (!dialog.hasAttribute('aria-label'))
        dialog.setAttribute('aria-label', dialog.querySelector('.lu-dialog-title')?.textContent?.trim() ?? '');
    const dismiss = () => {
        if (working(dialog)) return;
        dialog.close();
        close();
    };
    dialog.addEventListener('cancel', (ev) => {
        ev.preventDefault();
        dismiss();
    });
    dialog.addEventListener('click', (ev) => {
        if ((ev.target as Element).closest('[data-close]')) dismiss();
    });
    // A click outside closes it only with data-backdrop="close", and only
    // when it was pressed outside too: picking from a list that hangs below a
    // short dialog removes the list on press, and its click then lands on the
    // dialog's edge. A static backdrop nudges the dialog instead.
    let pressedOutside = false;
    dialog.addEventListener('pointerdown', (ev) => {
        pressedOutside = ev.target === dialog;
    });
    dialog.addEventListener('click', (ev) => {
        if (ev.target === dialog && pressedOutside) {
            if (dialog.dataset.backdrop === 'close') dismiss();
            else {
                dialog.removeAttribute('data-nudge');
                void dialog.offsetWidth; // restarts the animation
                dialog.setAttribute('data-nudge', '');
            }
        }
        pressedOutside = false;
    });
    show(dialog);
}

/** Shows the dialog if a patch left it closed, focusing its first field. */
export function show(dialog: HTMLDialogElement): void {
    if (dialog.open) return;
    dialog.showModal();
    dialog
        .querySelector<HTMLElement>(
            '[autofocus], input:not([type=hidden]):not(:disabled), select:not(:disabled), textarea:not(:disabled)',
        )
        ?.focus();
}
