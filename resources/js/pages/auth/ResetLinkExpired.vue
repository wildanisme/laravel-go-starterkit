<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import Button from '@/components/ui/Button.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();
</script>

<template>
    <GuestLayout
        :title="t('This link has expired')"
        :description="t('Reset links work once and expire after 60 minutes.')"
    >
        <Button :href="admin('/forgot-password')" class="w-full">{{ t('Request a new link') }}</Button>
    </GuestLayout>
</template>
