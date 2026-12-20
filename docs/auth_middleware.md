# Auth middleware

## Flow

1. user request with Authorization Bearer
2. auth middleware check the access token then inject the user to context
3. get user with helper UserFromContext
4. send the user to command or queries (if needed)

## What to do?

- Add auth middleware
- Add GetUserFromContext helper
-
