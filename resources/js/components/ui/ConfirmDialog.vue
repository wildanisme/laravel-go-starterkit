<script setup lang="ts">
import { ref, watch } from 'vue';

import Button from './Button.vue';

const props = withDefaults(
    defineProps<{
        open: boolean;
        title: string;
        description?: string;
        confirmLabel?: string;
        processing?: boolean;
        tone?: 'danger' | 'primary';
    }>(),
    { description: '', confirmLabel: 'Confirm', processing: false, tone: 'danger' },
);
const emit = defineEmits<{ confirm: []; cancel: [] }>();

const dialog = ref<HTMLDialogElement | null>(null);

watch(
    () => props.open,
    (open) => (open ? dialog.value?.showModal() : dialog.value?.close()),
);
</script>

<template>
    <dialog
        ref="dialog"
        class="m-auto w-full max-w-md rounded-xl border border-zinc-200 bg-white p-6 text-zinc-900 shadow-xl backdrop:bg-zinc-900/50 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100"
        @cancel.prevent="emit('cancel')"
    >
        <h2 class="text-lg font-semibold">{{ title }}</h2>
        <p v-if="description" class="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{{ description }}</p>
        <slot />
        <div class="mt-6 flex justify-end gap-2">
            <Button variant="secondary" @click="emit('cancel')">Cancel</Button>
            <Button :variant="tone" :disabled="processing" @click="emit('confirm')">{{ confirmLabel }}</Button>
        </div>
    </dialog>
</template>
