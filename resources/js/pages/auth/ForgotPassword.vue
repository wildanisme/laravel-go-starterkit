<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, useForm } from '@inertiajs/vue3';
import { Mail } from 'lucide-vue-next';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const form = useForm({ email: '' });
</script>

<template>
    <GuestLayout title="Forgot your password?" description="We'll email you a link to choose a new one.">
        <form class="grid gap-4" @submit.prevent="form.post(admin('/forgot-password'))">
            <Field label="Email address" for="email" :error="form.errors.email">
                <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="username"
                    required
                    autofocus
                    :invalid="!!form.errors.email"
                />
            </Field>

            <Button type="submit" class="w-full" :disabled="form.processing">
                <Mail class="size-4" aria-hidden="true" />
                Email reset link
            </Button>
        </form>

        <template #footer>
            Remembered it?
            <Link
                :href="admin('/login')"
                class="rounded-chip font-medium text-ink underline underline-offset-4 hover:text-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                Back to log in
            </Link>
        </template>
    </GuestLayout>
</template>
