<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { menuTitle } from '@/composables/useMenuTitle';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Permission } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{ permission: Permission }>();

const form = useForm({ label: props.permission.label });
</script>

<template>
    <AppLayout :title="t('Edit :name', { name: permission.name })">
        <form class="grid max-w-2xl gap-6" @submit.prevent="form.put(admin(`/permissions/${permission.id}`))">
            <div class="grid gap-4 rounded-card border border-rule p-6">
                <dl class="grid gap-4 text-sm sm:grid-cols-3">
                    <div>
                        <dt class="text-muted">{{ t('Name') }}</dt>
                        <dd class="mt-1 measured text-xs font-medium">{{ permission.name }}</dd>
                    </div>
                    <div>
                        <dt class="text-muted">{{ t('Menu') }}</dt>
                        <dd class="mt-1">{{ menuTitle(permission.menu) }}</dd>
                    </div>
                    <div>
                        <dt class="text-muted">{{ t('Roles') }}</dt>
                        <dd class="mt-1">{{ permission.roles_count ?? 0 }}</dd>
                    </div>
                </dl>
                <Field :label="t('Label')" for="label" :error="form.errors.label">
                    <Input id="label" v-model="form.label" required :invalid="!!form.errors.label" />
                </Field>
            </div>
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/permissions')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
