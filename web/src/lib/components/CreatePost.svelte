<script>
    import api from "../api";
    import { createEventDispatcher } from "svelte";

    const dispatch = createEventDispatcher();

    let title = "";
    let content = "";
    let tags = "";
    let loading = false;
    let error = "";

    async function handleSubmit() {
        if (!content || !title) {
            error = "Title and Content are required.";
            return;
        }

        loading = true;
        error = "";
        try {
            const tagList = tags
                .split(",")
                .map((t) => t.trim())
                .filter((t) => t !== "");

            // Payload: handler.createPostPayload = { title, content, tags }
            await api.post("/posts", {
                title,
                content,
                tags: tagList,
            });

            // Reset form
            title = "";
            content = "";
            tags = "";

            // Notify parent to refresh feed
            dispatch("postCreated");
        } catch (err) {
            console.error(err);
            error = err.response?.data?.error || "Failed to create post.";
        } finally {
            loading = false;
        }
    }
</script>

<div
    class="bg-white border border-gray-200 rounded-sm mb-6 max-w-xl mx-auto p-4 shadow-sm"
>
    <h3 class="text-lg font-semibold mb-4 text-gray-800">Create a New Post</h3>

    {#if error}
        <div class="bg-red-50 text-red-500 p-2 rounded mb-4 text-sm">
            {error}
        </div>
    {/if}

    <form on:submit|preventDefault={handleSubmit} class="space-y-4">
        <input
            type="text"
            bind:value={title}
            placeholder="Give your post a title..."
            class="w-full px-3 py-2 border border-gray-200 rounded-md focus:ring-1 focus:ring-ig-blue outline-none text-sm"
            required
        />

        <textarea
            bind:value={content}
            placeholder="What's on your mind?"
            rows="3"
            class="w-full px-3 py-2 border border-gray-200 rounded-md focus:ring-1 focus:ring-ig-blue outline-none text-sm resize-none"
            required
        ></textarea>

        <input
            type="text"
            bind:value={tags}
            placeholder="Tags (comma separated)..."
            class="w-full px-3 py-2 border border-gray-200 rounded-md focus:ring-1 focus:ring-ig-blue outline-none text-sm"
        />

        <div class="flex justify-end">
            <button
                type="submit"
                disabled={loading}
                class="bg-ig-blue text-white px-6 py-2 rounded-md font-semibold text-sm hover:bg-blue-600 disabled:opacity-50 transition-colors"
            >
                {#if loading}Posting...{:else}Post{/if}
            </button>
        </div>
    </form>
</div>
