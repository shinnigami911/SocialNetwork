<script>
    import { useNavigate, Link } from "svelte-navigator";
    import { token, user } from "../stores/auth";
    import api from "../lib/api";

    let username = "";
    let email = "";
    let password = "";
    let error = "";
    let loading = false;

    const navigate = useNavigate();

    async function handleRegister() {
        loading = true;
        error = "";
        try {
            // 1. Register User
            // Payload: handler.RegisterUserPayload = { username, email, password }
            const res = await api.post("/authentication/user", {
                username,
                email,
                password,
            });

            // Response: 201 Created -> handler.UserWithToken (based on swagger)
            // It returns { token, user: {...} } ideally, or we check the docs.
            // Swagger says "User Registered" schema: #/definitions/handler.UserWithToken

            const data = res.data.data;

            // Ideally the backend returns the token immediately?
            // If not, we redirect to login. But if it returns token, let's login automatically.
            // Let's assume response structure has token based on typical flow or check backend code if uncertain.
            // Based on previous files, RegisterUserHandler returns UserWithToken? Let's check Swagger later if issue.

            if (data.token) {
                token.set(data.token);
                user.set(data.user); // if user object is present
                navigate("/");
            } else {
                navigate("/login");
            }
        } catch (err) {
            console.error(err);
            error =
                err.response?.data?.error ||
                "Registration failed. Please try again.";
        } finally {
            loading = false;
        }
    }
</script>

<div
    class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8"
>
    <div class="max-w-md w-full space-y-8">
        <div class="bg-white p-8 rounded-lg shadow-md border border-gray-100">
            <div class="text-center mb-6">
                <h1
                    class="text-5xl font-bold bg-gradient-to-tr from-ig-yellow via-ig-primary to-ig-secondary bg-clip-text text-transparent mb-2"
                    style="font-family: 'Grand Hotel', cursive;"
                >
                    SocialGram
                </h1>
                <p class="text-gray-500 text-sm font-semibold">
                    Sign up to see photos and videos from your friends.
                </p>
            </div>

            {#if error}
                <div
                    class="bg-red-50 text-red-500 p-3 rounded mb-4 text-sm text-center"
                >
                    {error}
                </div>
            {/if}

            <form class="space-y-4" on:submit|preventDefault={handleRegister}>
                <div>
                    <label for="email" class="sr-only">Email address</label>
                    <input
                        id="email"
                        name="email"
                        type="email"
                        required
                        bind:value={email}
                        class="appearance-none rounded-sm relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-1 focus:ring-gray-400 focus:border-gray-400 focus:z-10 sm:text-sm bg-gray-50"
                        placeholder="Email address"
                    />
                </div>

                <div>
                    <label for="username" class="sr-only">Username</label>
                    <input
                        id="username"
                        name="username"
                        type="text"
                        required
                        bind:value={username}
                        class="appearance-none rounded-sm relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-1 focus:ring-gray-400 focus:border-gray-400 focus:z-10 sm:text-sm bg-gray-50"
                        placeholder="Username"
                    />
                </div>

                <div>
                    <label for="password" class="sr-only">Password</label>
                    <input
                        id="password"
                        name="password"
                        type="password"
                        required
                        bind:value={password}
                        class="appearance-none rounded-sm relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-1 focus:ring-gray-400 focus:border-gray-400 focus:z-10 sm:text-sm bg-gray-50"
                        placeholder="Password"
                    />
                </div>

                <div class="text-xs text-center text-gray-400 my-4">
                    By signing up, you agree to our Terms, Data Policy and
                    Cookies Policy.
                </div>

                <div>
                    <button
                        type="submit"
                        disabled={loading}
                        class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-ig-blue hover:bg-blue-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-70 transition-colors"
                    >
                        {#if loading}
                            Signing up...
                        {:else}
                            Sign Up
                        {/if}
                    </button>
                </div>
            </form>
        </div>

        <div
            class="bg-white p-6 rounded-lg shadow-md border border-gray-100 text-center"
        >
            <p class="text-sm text-gray-600">
                Have an account?
                <Link
                    to="/login"
                    class="font-medium text-ig-blue hover:text-blue-500"
                    >Log in</Link
                >
            </p>
        </div>
    </div>
</div>
