<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { menuTitle } from '@/composables/useMenuTitle';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Permission } from '@/types';

const props = defineProps<{ permission: Permission }>();

const form = useForm({ label: props.permission.label });
</script>

<template>
    <AppLayout :title="`Edit ${permission.name}`">
        <form class="grid max-w-2xl gap-6" @submit.prevent="form.put(admin(`/permissions/${permission.id}`))">
            <div
                class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
            >
                <dl class="grid gap-4 text-sm sm:grid-cols-3">
                    <div>
                        <dt class="text-zinc-500 dark:text-zinc-400">Name</dt>
                        <dd class="mt-1 font-mono text-xs font-medium">{{ permission.name }}</dd>
                    </div>
                    <div>
                        <dt class="text-zinc-500 dark:text-zinc-400">Menu</dt>
                        <dd class="mt-1">{{ menuTitle(permission.menu) }}</dd>
                    </div>
                    <div>
                        <dt class="text-zinc-500 dark:text-zinc-400">Roles</dt>
                        <dd class="mt-1">{{ permission.roles_count ?? 0 }}</dd>
                    </div>
                </dl>
                <Field label="Label" for="label" :error="form.errors.label">
                    <Input id="label" v-model="form.label" required :invalid="!!form.errors.label" />
                </Field>
            </div>
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/permissions')">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Save changes</Button>
            </div>
        </form>
    </AppLayout>
</template>
