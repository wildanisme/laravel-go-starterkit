<script setup lang="ts">
import Button from '@/components/ui/Button.vue';
import { useI18n } from '@/composables/useI18n';
import { usePublicUrl } from '@/composables/usePublicUrl';
import PublicLayout from '@/layouts/PublicLayout.vue';

const { t } = useI18n();
const url = usePublicUrl();
</script>

<template>
    <PublicLayout>
        <section class="mx-auto grid w-full max-w-6xl justify-items-start gap-4 px-4 py-24 sm:px-6">
            <p class="measured text-sm text-muted">404</p>
            <h1 class="text-4xl sm:text-5xl">{{ t('Page not found') }}</h1>
            <p class="max-w-xl text-muted">{{ t('The page you’re looking for doesn’t exist or was moved.') }}</p>
            <Button :href="url('/')" class="mt-2">{{ t('Back to the home page') }}</Button>
        </section>
    </PublicLayout>
</template>
