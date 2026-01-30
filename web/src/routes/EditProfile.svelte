<script>
    import { onMount } from "svelte";
    import { useNavigate } from "svelte-navigator";
    import { user as currentUser } from "../stores/auth";
    import api from "../lib/api";

    const navigate = useNavigate();

    let username = "";
    let email = "";
    let loading = false;
    let message = "";
    let error = "";

    onMount(() => {
        if ($currentUser) {
            username = $currentUser.username;
            email = $currentUser.email;
        }
    });

    async function handleUpdate() {
        loading = true;
        message = "";
        error = "";
        try {
            const res = await api.patch(`/users/update`, {
                username,
                email,
            });

            // Update the user store with new data
            currentUser.set(res.data.data);
            message = "Profile updated successfully!";
            setTimeout(() => {
                navigate(`/profile/${$currentUser.id}`);
            }, 1000);
        } catch (err) {
            console.error("Update error:", err);
            // Handle specific backend error structure {"error": "message"}
            if (err.response && err.response.data && err.response.data.error) {
                error = err.response.data.error;
            } else {
                error = "Failed to update profile. Please try again.";
            }
        } finally {
            loading = false;
        }
    }

    // Helper to clear errors when user starts typing
    $: if (username || email) {
        error = "";
    }
</script>

<div class="max-w-xl mx-auto py-12 px-4">
    <div class="bg-white border border-gray-200 rounded p-8">
        <h2 class="text-2xl font-semibold mb-8">Edit Profile</h2>

        {#if message}
            <div class="mb-4 p-3 bg-green-50 text-green-600 rounded text-sm">
                {message}
            </div>
        {/if}

        {#if error}
            <div class="mb-4 p-3 bg-red-50 text-red-600 rounded text-sm">
                {error}
            </div>
        {/if}

        <form on:submit|preventDefault={handleUpdate} class="space-y-6">
            <div>
                <label
                    for="username"
                    class="block text-sm font-semibold text-gray-700 mb-1"
                    >Username</label
                >
                <input
                    id="username"
                    type="text"
                    bind:value={username}
                    class="w-full px-3 py-2 border border-gray-300 rounded focus:border-gray-500 focus:ring-0 text-sm"
                    required
                />
            </div>

            <div>
                <label
                    for="email"
                    class="block text-sm font-semibold text-gray-700 mb-1"
                    >Email</label
                >
                <input
                    id="email"
                    type="email"
                    bind:value={email}
                    class="w-full px-3 py-2 border border-gray-300 rounded focus:border-gray-500 focus:ring-0 text-sm"
                    required
                />
            </div>

            <div class="pt-4 flex items-center space-x-4">
                <button
                    type="submit"
                    disabled={loading}
                    class="px-6 py-2 bg-ig-blue text-white rounded font-semibold text-sm hover:bg-blue-600 disabled:opacity-50"
                >
                    {#if loading}Saving...{:else}Save Changes{/if}
                </button>
                <button
                    type="button"
                    on:click={() => navigate(-1)}
                    class="text-sm font-semibold text-gray-500 hover:text-gray-800"
                >
                    Cancel
                </button>
            </div>
        </form>
    </div>
</div>
