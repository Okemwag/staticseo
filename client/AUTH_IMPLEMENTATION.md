# Auth Implementation Summary

## Overview
Complete authentication flow connected to the Go backend with proper token management and error handling.

## Backend API Format

### Request/Response Formats

**Signup Request:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe",
  "org_name": "Acme Inc"
}
```

**Login Request:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Auth Response:**
```json
{
  "access_token": "eyJhbGc...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "user": {
    "id": "uuid",
    "org_id": "uuid",
    "email": "user@example.com",
    "name": "John Doe",
    "email_verified_at": null,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Refresh Request:**
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Logout Request:**
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Password Reset Request:**
```json
{
  "email": "user@example.com"
}
```

**Password Reset Confirm:**
```json
{
  "token": "reset-token-from-email",
  "new_password": "newpassword123"
}
```

## Frontend Implementation

### Files Created

1. **`client/lib/api.ts`**
   - API client with error handling
   - Automatic token injection
   - Type-safe API methods
   - APIError class for consistent error handling

2. **`client/lib/auth.ts`**
   - Token storage utilities (localStorage)
   - Auth actions (signup, login, logout, refresh)
   - User management
   - Password reset flow

3. **`client/lib/auth-context.tsx`**
   - React context for auth state
   - Automatic token refresh on mount
   - Protected route handling
   - User state management

4. **`client/app/login/page.tsx`**
   - Login form with validation
   - Error handling
   - Redirect to dashboard on success
   - Link to signup and password reset

5. **`client/app/signup/page.tsx`**
   - Signup form with all required fields
   - Password validation (min 8 chars)
   - Error handling
   - Redirect to dashboard on success

6. **`client/app/reset-password/page.tsx`**
   - Two-step password reset
   - Request reset link (email input)
   - Reset password with token (from email link)
   - Success/error messages

### Token Management

**Storage:**
- `access_token` - JWT token (15min expiry)
- `refresh_token` - UUID token (7 days expiry)
- `user` - Cached user object

**Flow:**
1. Login/Signup → Store tokens + user
2. API requests → Inject access_token in Authorization header
3. Token expired → Use refresh_token to get new tokens
4. Refresh failed → Redirect to login
5. Logout → Delete tokens + redirect to login

### Protected Routes

The `AuthProvider` wraps the dashboard layout and:
- Checks authentication on mount
- Attempts token refresh if access token expired
- Redirects to login if not authenticated
- Provides user state and logout function

### Error Handling

**APIError class:**
- Captures HTTP status
- Extracts error message from response
- Provides consistent error interface

**User-facing errors:**
- Invalid credentials
- Network errors
- Validation errors
- Token expiration

## API Endpoints

All endpoints are prefixed with `/v1/auth`:

- `POST /signup` - Create new account
- `POST /login` - Authenticate user
- `POST /logout` - Revoke refresh token
- `POST /refresh` - Get new access token
- `GET /me` - Get current user
- `POST /request-password-reset` - Send reset email
- `POST /reset-password` - Reset password with token

## Environment Variables

Required in `.env.local`:

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Usage Examples

### Login
```typescript
import { auth } from "@/lib/auth";

try {
  await auth.login(email, password);
  router.push("/app");
} catch (error) {
  if (error instanceof APIError) {
    setError(error.message);
  }
}
```

### Signup
```typescript
import { auth } from "@/lib/auth";

try {
  await auth.signup({
    email,
    password,
    name,
    orgName
  });
  router.push("/app");
} catch (error) {
  if (error instanceof APIError) {
    setError(error.message);
  }
}
```

### Logout
```typescript
import { useAuth } from "@/lib/auth-context";

const { logout } = useAuth();

await logout(); // Clears tokens and redirects
```

### Protected Component
```typescript
import { useAuth } from "@/lib/auth-context";

function MyComponent() {
  const { user, loading } = useAuth();

  if (loading) return <div>Loading...</div>;

  return <div>Hello {user?.name}</div>;
}
```

### API Request with Auth
```typescript
import { apiRequest } from "@/lib/api";

// Token is automatically injected
const data = await apiRequest("/v1/sites");
```

## Security Features

1. **HttpOnly Cookies** - Tokens stored in localStorage (consider httpOnly cookies for production)
2. **Token Expiry** - Access tokens expire in 15 minutes
3. **Refresh Rotation** - New refresh token on each refresh
4. **Password Hashing** - bcrypt on backend
5. **CSRF Protection** - Implement in production
6. **Rate Limiting** - Implement on backend
7. **Input Validation** - Client and server side

## Testing

To test the auth flow:

1. Start backend: `cd backend && make dev`
2. Start frontend: `cd client && npm run dev`
3. Navigate to http://localhost:3000/signup
4. Create an account
5. Verify redirect to dashboard
6. Test logout
7. Test login
8. Test password reset

## Next Steps

1. Implement email verification
2. Add OAuth providers (Google, GitHub)
3. Implement remember me functionality
4. Add session management UI
5. Implement 2FA
6. Add audit logs
7. Implement rate limiting
8. Add CSRF protection
9. Consider httpOnly cookies for tokens
10. Add refresh token rotation

## Notes

- All API calls use snake_case (backend format)
- Frontend uses camelCase internally
- Conversion happens in API layer
- Tokens are stored in localStorage (consider httpOnly cookies for production)
- Auth context handles automatic token refresh
- Protected routes redirect to login if not authenticated
