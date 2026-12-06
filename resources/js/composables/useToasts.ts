import { reactive } from 'vue';

export type ToastKind = 'success' | 'error';

export interface Toast {
    id: number;
    kind: ToastKind;
    message: string;
}

const toasts = reactive<Toast[]>([]);
let nextID = 1;

function dismiss(id: number) {
    const index = toasts.findIndex((toast) => toast.id === id);
    if (index !== -1) toasts.splice(index, 1);
}

function push(message: string, kind: ToastKind = 'success') {
    const id = nextID++;
    toasts.push({ id, kind, message });
    setTimeout(() => dismiss(id), 4000);
}

/**
 * Shows server flash data: a "toast" string as success and an "error" string
 * as an error. Pages may also push toasts of their own.
 */
export function pushFlash(flash: Record<string, unknown> | undefined) {
    if (typeof flash?.toast === 'string') push(flash.toast, 'success');
    if (typeof flash?.error === 'string') push(flash.error, 'error');
}

export function useToasts() {
    return { toasts, push, dismiss };
}
