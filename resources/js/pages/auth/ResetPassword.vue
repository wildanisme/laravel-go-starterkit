<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';
import { KeyRound } from 'lucide-vue-next';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const props = defineProps<{ token: string; email: string }>();

const form = useForm({ token: props.token, email: props.email, password: '', password_confirmation: '' });

function submit() {
    form.post(admin('/reset-password'), { onFinish: () => form.reset('password', 'password_confirmation') });
}
</script>

<template>
    <GuestLayout title="Choose a new password" description="Your new password must be at least 8 characters.">
        <form class="grid gap-4" @submit.prevent="submit">
            <Field label="Email address" for="email" :error="form.errors.email">
                <Input id="email" v-model="form.email" type="email" autocomplete="username" readonly />
            </Field>

            <Field label="New password" for="password" :error="form.errors.password">
                <Input
                    id="password"
                    v-model="form.password"
                    type="password"
                    autocomplete="new-password"
                    required
                    autofocus
                    :invalid="!!form.errors.password"
                />
            </Field>

            <Field label="Confirm password" for="password_confirmation">
                <Input
                    id="password_confirmation"
                    v-model="form.password_confirmation"
                    type="password"
                    autocomplete="new-password"
                    required
                />
            </Field>

            <Button type="submit" class="w-full" :disabled="form.processing">
                <KeyRound class="size-4" aria-hidden="true" />
                Reset password
            </Button>
        </form>
    </GuestLayout>
</template>
