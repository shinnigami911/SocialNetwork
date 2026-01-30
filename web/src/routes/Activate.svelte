<script>
    import { onMount } from "svelte";
    import { useParams, useNavigate } from "svelte-navigator";
    import api from "../lib/api";

    const params = useParams();
    const navigate = useNavigate();

    let status = "activating"; // activating, success, error
    let message = "Verifying your account...";

    onMount(async () => {
        const token = $params.token;
        try {
            await api.put(`/users/activate/${token}`);
            status = "success";
            message = "Account activated successfully! You can now log in.";
            setTimeout(() => navigate("/login"), 3000);
        } catch (err) {
            console.error(err);
            status = "error";
            message =
                err.response?.data?.error ||
                "Activation failed. The link may be expired or invalid.";
        }
    });
</script>

<div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div
        class="max-w-md w-full bg-white p-8 rounded-lg shadow-md text-center border border-gray-100"
    >
        <h1 class="text-2xl font-bold mb-4">Account Activation</h1>

        {#if status === "activating"}
            <div
                class="animate-spin rounded-full h-8 w-8 border-b-2 border-ig-blue mx-auto mb-4"
            ></div>
        {/if}

        <p class={status === "error" ? "text-red-500" : "text-gray-600"}>
            {message}
        </p>

        {#if status !== "activating"}
            <button
                on:click={() => navigate("/login")}
                class="mt-6 text-ig-blue font-semibold hover:underline"
            >
                Back to Login
            </button>
        {/if}
    </div>
</div>
