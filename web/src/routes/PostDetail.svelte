<script>
    import { onMount } from "svelte";
    import { useParams, useNavigate, Link } from "svelte-navigator";
    import api from "../lib/api";
    import { formatDistanceToNow } from "date-fns";
    import { user as currentUser } from "../stores/auth";

    const params = useParams();
    const navigate = useNavigate();

    let post = null;
    let loading = true;
    let error = "";
    let commentContent = "";
    let commentLoading = false;

    // Edit mode state
    let isEditing = false;
    let editTitle = "";
    let editContent = "";
    let editLoading = false;

    $: postId = $params.id;

    async function loadPost() {
        loading = true;
        try {
            const res = await api.get(`/posts/${postId}`);
            post = res.data.data;
            editTitle = post.title;
            editContent = post.content;
        } catch (err) {
            console.error(err);
            error = "Post not found.";
        } finally {
            loading = false;
        }
    }

    async function handleAddComment() {
        if (!commentContent) return;
        commentLoading = true;
        try {
            await api.post(`/posts/${postId}/comments`, {
                content: commentContent,
            });
            commentContent = "";
            loadPost(); // Refresh to see new comment
        } catch (err) {
            console.error(err);
            alert("Failed to add comment.");
        } finally {
            commentLoading = false;
        }
    }

    async function handleDeletePost() {
        if (!confirm("Are you sure you want to delete this post?")) return;
        try {
            await api.delete(`/posts/${postId}`);
            navigate("/");
        } catch (err) {
            console.error(err);
            alert("Failed to delete post.");
        }
    }

    async function handleUpdatePost() {
        editLoading = true;
        try {
            const res = await api.patch(`/posts/${postId}`, {
                title: editTitle,
                content: editContent,
            });
            post = res.data.data;
            isEditing = false;
        } catch (err) {
            console.error(err);
            alert("Failed to update post.");
        } finally {
            editLoading = false;
        }
    }

    onMount(loadPost);
</script>

<div class="max-w-2xl mx-auto py-8 px-4">
    {#if loading}
        <div class="flex justify-center py-10">
            <div
                class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"
            ></div>
        </div>
    {:else if error}
        <div class="text-center text-red-500 py-10">{error}</div>
    {:else if post}
        <div class="bg-white border border-gray-200 rounded-sm shadow-sm">
            <!-- Header -->
            <div class="flex items-center p-3 border-b border-gray-100">
                <Link
                    to={`/profile/${post.userID}`}
                    class="flex items-center flex-1 hover:opacity-80 transition-opacity"
                >
                    <img
                        src={`https://ui-avatars.com/api/?name=${post.user?.username || "U"}&background=random`}
                        alt="avatar"
                        class="h-8 w-8 rounded-full"
                    />
                    <span class="ml-3 font-semibold text-sm"
                        >{post.user?.username || "Unknown"}</span
                    >
                </Link>

                {#if $currentUser && $currentUser.id === post.userID}
                    <div class="flex items-center space-x-3">
                        <button
                            on:click={() => (isEditing = !isEditing)}
                            class="text-ig-blue text-sm font-semibold"
                        >
                            {isEditing ? "Cancel" : "Edit"}
                        </button>
                        <button
                            on:click={handleDeletePost}
                            class="text-red-500 text-sm font-semibold"
                            >Delete</button
                        >
                    </div>
                {/if}
            </div>

            <!-- Content -->
            <div class="p-4">
                {#if isEditing}
                    <form
                        on:submit|preventDefault={handleUpdatePost}
                        class="space-y-4"
                    >
                        <input
                            type="text"
                            bind:value={editTitle}
                            class="w-full px-3 py-2 border border-gray-300 rounded text-sm focus:border-gray-500 outline-none"
                            placeholder="Post Title"
                            required
                        />
                        <textarea
                            bind:value={editContent}
                            rows="5"
                            class="w-full px-3 py-2 border border-gray-300 rounded text-sm focus:border-gray-500 outline-none resize-none"
                            placeholder="Post Content"
                            required
                        ></textarea>
                        <div class="flex justify-end">
                            <button
                                type="submit"
                                disabled={editLoading}
                                class="bg-ig-blue text-white px-4 py-1.5 rounded text-sm font-semibold disabled:opacity-50"
                            >
                                {editLoading ? "Updating..." : "Update Post"}
                            </button>
                        </div>
                    </form>
                {:else}
                    <h2 class="text-xl font-bold mb-2">{post.title}</h2>
                    <p class="text-gray-800 whitespace-pre-wrap">
                        {post.content}
                    </p>
                    <div class="mt-4 flex flex-wrap gap-2">
                        {#each post.tags || [] as tag}
                            <span class="text-ig-blue text-sm">#{tag}</span>
                        {/each}
                    </div>
                    <div class="mt-4 text-xs text-gray-400">
                        {formatDistanceToNow(new Date(post.createdAt), {
                            addSuffix: true,
                        })}
                    </div>
                {/if}
            </div>

            <!-- Comments Section -->
            <div class="border-t border-gray-100 p-4">
                <h3 class="font-semibold text-sm mb-4">Comments</h3>
                <div class="space-y-4 mb-6">
                    {#each post.comments || [] as comment}
                        <div class="flex space-x-3 text-sm">
                            <span class="font-semibold"
                                >{comment.user?.username || "user"}:</span
                            >
                            <span class="text-gray-700">{comment.content}</span>
                        </div>
                    {:else}
                        <p class="text-gray-400 text-sm italic">
                            No comments yet.
                        </p>
                    {/each}
                </div>

                <form
                    on:submit|preventDefault={handleAddComment}
                    class="flex items-center border-t border-gray-100 pt-4"
                >
                    <input
                        type="text"
                        bind:value={commentContent}
                        placeholder="Add a comment..."
                        class="flex-1 text-sm border-none focus:ring-0 outline-none"
                    />
                    <button
                        type="submit"
                        disabled={commentLoading || !commentContent}
                        class="text-ig-blue font-semibold text-sm disabled:opacity-50"
                    >
                        {#if commentLoading}Sending...{:else}Post{/if}
                    </button>
                </form>
            </div>
        </div>
    {/if}
</div>
