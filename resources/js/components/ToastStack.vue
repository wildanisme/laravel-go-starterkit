<script setup lang="ts">
import { CircleAlert, CircleCheck, X } from 'lucide-vue-next';

import { useToasts } from '@/composables/useToasts';

const { toasts, dismiss } = useToasts();
</script>

<template>
    <div class="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex flex-col items-center gap-2 px-4 sm:items-end">
        <TransitionGroup
            enter-from-class="translate-y-2 opacity-0"
            enter-active-class="transition duration-200"
            leave-to-class="opacity-0"
            leave-active-class="transition duration-150"
        >
            <div
                v-for="toast in toasts"
                :key="toast.id"
                role="status"
                class="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-lg border bg-white p-4 text-sm shadow-lg dark:bg-zinc-900"
                :class="
                    toast.kind === 'error'
                        ? 'border-red-200 dark:border-red-900'
                        : 'border-zinc-200 dark:border-zinc-800'
                "
            >
                <CircleAlert v-if="toast.kind === 'error'" class="size-5 shrink-0 text-red-600" aria-hidden="true" />
                <CircleCheck v-else class="size-5 shrink-0 text-emerald-600" aria-hidden="true" />
                <p class="flex-1">{{ toast.message }}</p>
                <button
                    type="button"
                    class="text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-200"
                    aria-label="Dismiss"
                    @click="dismiss(toast.id)"
                >
                    <X class="size-4" aria-hidden="true" />
                </button>
            </div>
        </TransitionGroup>
    </div>
</template>
