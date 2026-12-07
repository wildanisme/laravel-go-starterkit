<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Head, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import Button from '@/components/ui/Button.vue';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();

const copy = computed<Record<number, { title: string; description: string }>>(() => ({
    403: { title: t('Access denied'), description: t('You don’t have permission to view this page.') },
    404: { title: t('Page not found'), description: t('The page you’re looking for doesn’t exist or was moved.') },
    419: { title: t('Page expired'), description: t('Your session expired. Refresh the page and try again.') },
    429: { title: t('Too many requests'), description: t('Slow down a little, then try again.') },
    500: {
        title: t('Something went wrong'),
        description: t('An unexpected error occurred on our side. Please try again.'),
    },
    503: { title: t('Down for maintenance'), description: t('We’ll be back shortly.') },
}));

const content = computed(
    () =>
        copy.value[props.error.status] ?? {
            title: t('Error'),
            description: props.error.message || t('Something went wrong.'),
        },
);
function reload() {
    window.location.reload();
}

const signedIn = computed(() => Boolean(usePage<SharedProps>().props.auth?.user));
</script>

<template>
    <Head :title="content.title" />
    <div class="flex min-h-screen flex-col bg-paper">
        <header class="flex h-14 items-center border-b border-rule px-4 sm:px-6">
            <AppLogo />
        </header>
        <main class="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center px-4 py-12">
            <p class="measured text-sm text-cool">{{ error.status }}</p>
            <h1 class="mt-2 text-display">{{ content.title }}</h1>
            <p class="mt-3 text-muted">
                {{ error.status === 403 && error.message ? error.message : content.description }}
            </p>
            <div class="mt-8 flex gap-2">
                <Button v-if="error.status === 419" @click="reload">{{ t('Refresh') }}</Button>
                <Button
                    :variant="error.status === 419 ? 'secondary' : 'primary'"
                    :href="signedIn ? admin('/dashboard') : '/'"
                >
                    {{ signedIn ? t('Back to dashboard') : t('Go home') }}
                </Button>
            </div>
        </main>
    </div>
</template>
