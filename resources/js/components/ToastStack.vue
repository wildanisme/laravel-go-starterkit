<script setup lang="ts">
import { CircleAlert, CircleCheck, X } from 'lucide-vue-next';

import { useToasts } from '@/composables/useToasts';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const { toasts, dismiss } = useToasts();
</script>

<template>
    <div
        class="pointer-events-none fixed inset-x-0 bottom-4 z-(--z-toast) flex flex-col items-center gap-2 px-4 sm:items-end"
        aria-live="polite"
    >
        <TransitionGroup
            enter-from-class="translate-y-2 opacity-0"
            enter-active-class="transition-[translate,opacity] duration-(--dur-short) ease-out"
            leave-to-class="opacity-0"
            leave-active-class="transition-opacity duration-(--dur-micro)"
        >
            <div
                v-for="toast in toasts"
                :key="toast.id"
                role="status"
                class="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-card border bg-paper-2 p-4 text-sm text-ink"
                :class="toast.kind === 'error' ? 'border-bad/50' : 'border-rule-2'"
            >
                <CircleAlert v-if="toast.kind === 'error'" class="mt-px size-4 shrink-0 text-bad" aria-hidden="true" />
                <CircleCheck v-else class="mt-px size-4 shrink-0 text-ok" aria-hidden="true" />
                <p class="flex-1">{{ toast.message }}</p>
                <button
                    type="button"
                    class="-m-1 rounded-chip p-1 text-muted transition-colors duration-(--dur-micro) hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
                    :aria-label="t('Dismiss')"
                    @click="dismiss(toast.id)"
                >
                    <X class="size-4" aria-hidden="true" />
                </button>
            </div>
        </TransitionGroup>
    </div>
</template>
