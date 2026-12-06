<script setup lang="ts">
import Button from '@/components/ui/Button.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';
</script>

<template>
    <GuestLayout title="This link has expired" description="Reset links work once and expire after 60 minutes.">
        <Button href="/forgot-password" class="w-full">Request a new link</Button>
    </GuestLayout>
</template>
