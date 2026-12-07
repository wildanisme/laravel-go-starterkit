<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import type { Role } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

export interface UserFormData {
    name: string;
    email: string;
    password: string;
    password_confirmation: string;
    is_active: boolean;
    role_ids: number[];
}

defineProps<{ form: InertiaForm<UserFormData>; roles: Role[]; editing?: boolean }>();
</script>

<template>
    <div class="grid gap-6 rounded-card border border-rule p-6">
        <div class="grid gap-4 sm:grid-cols-2">
            <Field :label="t('Name')" for="name" :error="form.errors.name">
                <Input id="name" v-model="form.name" autocomplete="off" required :invalid="!!form.errors.name" />
            </Field>
            <Field :label="t('Email address')" for="email" :error="form.errors.email">
                <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="off"
                    required
                    :invalid="!!form.errors.email"
                />
            </Field>
            <Field :label="editing ? t('New password') : t('Password')" for="password" :error="form.errors.password">
                <Input
                    id="password"
                    v-model="form.password"
                    type="password"
                    autocomplete="new-password"
                    :required="!editing"
                    :placeholder="editing ? t('Leave blank to keep the current password') : ''"
                    :invalid="!!form.errors.password"
                />
            </Field>
            <Field :label="t('Confirm password')" for="password_confirmation">
                <Input
                    id="password_confirmation"
                    v-model="form.password_confirmation"
                    type="password"
                    autocomplete="new-password"
                    :required="!editing"
                />
            </Field>
        </div>

        <fieldset class="grid gap-2">
            <legend class="mb-2 text-sm font-medium">{{ t('Roles') }}</legend>
            <div class="grid gap-2 sm:grid-cols-3">
                <label
                    v-for="role in roles"
                    :key="role.id"
                    class="flex items-center gap-2 flex h-10 cursor-pointer items-center gap-2 rounded-pill border border-rule px-3 text-sm transition-colors duration-(--dur-micro) hover:border-rule-2 has-checked:border-accent/60 has-checked:bg-accent-soft/50"
                >
                    <input v-model="form.role_ids" type="checkbox" :value="role.id" class="size-4 accent-accent" />
                    {{ role.label }}
                </label>
            </div>
            <InputError :message="form.errors.role_ids" />
        </fieldset>

        <div class="grid gap-1">
            <label class="flex items-center gap-2 text-sm">
                <Checkbox v-model="form.is_active" />
                {{ t('Active (inactive users can’t log in)') }}
            </label>
            <InputError :message="form.errors.is_active" />
        </div>
    </div>
</template>
