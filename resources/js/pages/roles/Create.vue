<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import RoleForm, { type RoleFormData } from '@/components/roles/RoleForm.vue';
import Button from '@/components/ui/Button.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';

defineProps<{ menus: Menu[] }>();

const form = useForm<RoleFormData>({ name: '', label: '', permission_ids: [] });
</script>

<template>
    <AppLayout title="New role">
        <form class="grid max-w-5xl gap-6" @submit.prevent="form.post('/roles')">
            <RoleForm :form="form" :menus="menus" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" href="/roles">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Create role</Button>
            </div>
        </form>
    </AppLayout>
</template>
