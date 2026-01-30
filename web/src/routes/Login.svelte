<script>
    import { useNavigate, Link } from "svelte-navigator";
    import { token, user } from "../stores/auth";
    import api from "../lib/api";

    let email = "";
    let password = "";
    let error = "";
    let loading = false;

    const navigate = useNavigate();

    async function handleLogin() {
        loading = true;
        error = "";
        try {
            // 1. Get Token
            // Payload matches handler.CreateUserTokenPayload: { email, password }
            const tokenRes = await api.post("/authentication/token", {
                email,
                password,
            });
            const tokenVal = tokenRes.data.data; // The response is wrapped in { data: ... }

            token.set(tokenVal);

            // 2. Decode JWT to get user ID
            try {
                const base64Url = tokenVal.split(".")[1];
                const base64 = base64Url.replace(/-/g, "+").replace(/_/g, "/");
                const jsonPayload = decodeURIComponent(
                    atob(base64)
                        .split("")
                        .map(function (c) {
                            return (
                                "%" +
                                ("00" + c.charCodeAt(0).toString(16)).slice(-2)
                            );
                        })
                        .join(""),
                );

                const payload = JSON.parse(jsonPayload);
                console.log("Decoded JWT Payload:", payload);

                user.set({
                    id: payload.sub,
                    email: email,
                });
            } catch (e) {
                console.error("Failed to decode token", e);
                user.set({ email });
            }

            navigate("/");
        } catch (err) {
            console.error(err);
            error =
                err.response?.data?.error ||
                "Login failed. Please check your credentials.";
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
            <div class="text-center mb-8">
                <h1
                    class="text-5xl font-bold bg-gradient-to-tr from-ig-yellow via-ig-primary to-ig-secondary bg-clip-text text-transparent mb-2"
                    style="font-family: 'Grand Hotel', cursive;"
                >
                    SocialGram
                </h1>
                <p class="text-gray-500 text-sm">
                    Sign in to see photos and videos from your friends.
                </p>
            </div>

            {#if error}
                <div
                    class="bg-red-50 text-red-500 p-3 rounded mb-4 text-sm text-center"
                >
                    {error}
                </div>
            {/if}

            <form class="space-y-4" on:submit|preventDefault={handleLogin}>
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

                <div>
                    <button
                        type="submit"
                        disabled={loading}
                        class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-ig-blue hover:bg-blue-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-70 transition-colors"
                    >
                        {#if loading}
                            Logging in...
                        {:else}
                            Log In
                        {/if}
                    </button>
                </div>
            </form>

            <div class="mt-6 flex items-center justify-center">
                <div class="text-sm">
                    <a
                        href="#"
                        class="font-medium text-ig-blue hover:text-blue-500"
                    >
                        Forgot password?
                    </a>
                </div>
            </div>
        </div>

        <div
            class="bg-white p-6 rounded-lg shadow-md border border-gray-100 text-center"
        >
            <p class="text-sm text-gray-600">
                Don't have an account?
                <Link
                    to="/register"
                    class="font-medium text-ig-blue hover:text-blue-500"
                    >Sign up</Link
                >
            </p>
        </div>
    </div>
</div>
