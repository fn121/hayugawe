"use client";

import { useActionState } from "react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { LoginActionState } from "../schemas";
import { loginActionWithState } from "../actions";

const initialState: LoginActionState = {
  success: false,
};

export function LoginForm({ ...props }: React.ComponentProps<typeof Card>) {
  const [state, formAction, isPending] = useActionState(
    loginActionWithState,
    initialState,
  );

  return (
    <Card {...props}>
      <CardHeader>
        <CardTitle>Login to your account</CardTitle>
        <CardDescription>Enter your information below to login</CardDescription>
      </CardHeader>
      <CardContent>
        <form data-testid="login-form" action={formAction}>
          <FieldGroup>
            {/* Pesan error atau sukses global */}
            {state.message && (
              <div
                role="alert"
                className={`rounded-md p-3 text-sm ${
                  state.success
                    ? "bg-green-50 text-green-700 border border-green-200"
                    : "bg-destructive/15 text-destructive border border-destructive/20"
                }`}
              >
                {state.message}
              </div>
            )}

            {/* Field Email */}
            <Field data-invalid={!!state.fieldErrors?.email}>
              <FieldLabel htmlFor="email">Email</FieldLabel>
              <Input
                id="email"
                name="email"
                type="email"
                placeholder="m@example.com"
                disabled={isPending}
                aria-invalid={!!state.fieldErrors?.email}
                required
              />
              {state.fieldErrors?.email && (
                <FieldError>{state.fieldErrors.email[0]}</FieldError>
              )}
            </Field>

            {/* Field Password */}
            <Field data-invalid={!!state.fieldErrors?.password}>
              <FieldLabel htmlFor="password">Password</FieldLabel>
              <Input
                id="password"
                name="password"
                type="password"
                disabled={isPending}
                aria-invalid={!!state.fieldErrors?.password}
                required
              />
              {state.fieldErrors?.password && (
                <FieldError>{state.fieldErrors.password[0]}</FieldError>
              )}
            </Field>

            {/* Submit Button & Link */}
            <FieldGroup>
              <Field>
                <Button type="submit" disabled={isPending}>
                  {isPending ? "signing in..." : "Login"}
                </Button>
                <FieldDescription className="px-6 text-center">
                  Not have an account? <a href="/auth/register">Register</a>
                </FieldDescription>
              </Field>
            </FieldGroup>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
  );
}
