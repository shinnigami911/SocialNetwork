<script>
    import { onMount } from "svelte";
    import api from "../lib/api";
    import Post from "../lib/components/Post.svelte";
    import CreatePost from "../lib/components/CreatePost.svelte";

    let posts = [];
    let loading = true;
    let error = null;

    async function fetchFeed() {
        try {
            const res = await api.get("/users/feed");
            posts = res.data.data || [];
        } catch (err) {
            console.error(err);
            error = "Failed to load feed.";
        } finally {
            loading = false;
        }
    }

    onMount(() => {
        fetchFeed();
    });
</script>

<div class="max-w-xl mx-auto py-8">
    <CreatePost on:postCreated={fetchFeed} />

    {#if loading}
        <div class="flex justify-center py-10">
            <div
                class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"
            ></div>
        </div>
    {:else if error}
        <div class="text-center text-red-500 py-10">{error}</div>
    {:else if posts.length === 0}
        <div class="text-center text-gray-500 py-10">
            <p class="text-lg">Welcome to SocialGram!</p>
            <p class="text-sm">Follow users to see their posts here.</p>
        </div>
    {:else}
        {#each posts as post (post.id)}
            <Post {post} />
        {/each}
    {/if}
</div>
