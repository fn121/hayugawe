"use client";

import { useActionState } from "react";
import { registerActionWithState } from "@/app/auth/register/actions";
import { RegisterActionState } from "@/app/auth/register/schemas";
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

const initialState: RegisterActionState = {
  success: false,
};

export function SignupForm({ ...props }: React.ComponentProps<typeof Card>) {
  const [state, formAction, isPending] = useActionState(
    registerActionWithState,
    initialState,
  );

  return (
    <Card {...props}>
      <CardHeader>
        <CardTitle>Create an account</CardTitle>
        <CardDescription>
          Enter your information below to create your account
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form action={formAction}>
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
              {state.fieldErrors?.email ? (
                <FieldError>{state.fieldErrors.email[0]}</FieldError>
              ) : (
                <FieldDescription>
                  We&apos;ll use this to contact you. We will not share your
                  email with anyone else.
                </FieldDescription>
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
              {state.fieldErrors?.password ? (
                <FieldError>{state.fieldErrors.password[0]}</FieldError>
              ) : (
                <FieldDescription>
                  Must be between 8 and 32 characters long.
                </FieldDescription>
              )}
            </Field>

            {/* Field Confirm Password */}
            <Field data-invalid={!!state.fieldErrors?.confirm_password}>
              <FieldLabel htmlFor="confirm_password">
                Confirm Password
              </FieldLabel>
              <Input
                id="confirm_password"
                name="confirm_password"
                type="password"
                disabled={isPending}
                aria-invalid={!!state.fieldErrors?.confirm_password}
                required
              />
              {state.fieldErrors?.confirm_password ? (
                <FieldError>{state.fieldErrors.confirm_password[0]}</FieldError>
              ) : (
                <FieldDescription>
                  Please confirm your password.
                </FieldDescription>
              )}
            </Field>

            {/* Submit Button & Link */}
            <FieldGroup>
              <Field>
                <Button type="submit" disabled={isPending}>
                  {isPending ? "Creating Account..." : "Create Account"}
                </Button>
                <FieldDescription className="px-6 text-center">
                  Already have an account? <a href="/auth/login">Sign in</a>
                </FieldDescription>
              </Field>
            </FieldGroup>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
  );
}
