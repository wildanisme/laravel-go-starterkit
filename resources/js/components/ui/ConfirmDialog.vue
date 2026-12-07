<script setup lang="ts">
import { ref, watch } from 'vue';

import Button from './Button.vue';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = withDefaults(
    defineProps<{
        open: boolean;
        title: string;
        description?: string;
        confirmLabel?: string;
        processing?: boolean;
        tone?: 'danger' | 'primary';
    }>(),
    { description: '', confirmLabel: undefined, processing: false, tone: 'danger' },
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
        class="m-auto w-[calc(100%-2rem)] max-w-md rounded-card border border-rule-2 bg-paper-2 p-6 text-ink backdrop:bg-paper-3/75"
        @cancel.prevent="emit('cancel')"
    >
        <h2 class="text-section">{{ title }}</h2>
        <p v-if="description" class="mt-2 text-sm text-muted">{{ description }}</p>
        <slot />
        <div class="mt-6 flex justify-end gap-2">
            <Button variant="secondary" @click="emit('cancel')">{{ t('Cancel') }}</Button>
            <Button :variant="tone" :disabled="processing" @click="emit('confirm')">{{
                confirmLabel ?? t('Confirm')
            }}</Button>
        </div>
    </dialog>
</template>
