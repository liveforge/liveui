import { confirm, type ConfirmTone } from './confirm';
import { send } from './send';

type Push = (event: string, args?: Record<string, unknown>) => void;
type Set = (prop: 'open', value: boolean) => void;

interface Props {
    action: string;
    method: 'post' | 'put' | 'patch' | 'delete';
    label: string;
    tone: ConfirmTone;
}

const text = (el: HTMLElement, part: string) => el.querySelector(`[data-${part}]`)?.textContent?.trim() ?? '';

/** Asks ConfirmAction's question; yes sends its request and pushes Done, no closes it. */
export async function ask(el: HTMLElement, props: Props, push: Push, set: Set): Promise<void> {
    const done = await confirm({
        title: text(el, 'title'),
        text: text(el, 'text') || undefined,
        confirmLabel: props.label,
        tone: props.tone,
        run: async () => {
            const errors = await send(props.method, props.action);
            return errors ? (errors.form ?? Object.values(errors)[0]) : undefined;
        },
    });
    if (done) push('Done');
    else set('open', false);
}
