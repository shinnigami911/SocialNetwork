<script>
    import { onMount } from "svelte";
    import { useParams, Link, useNavigate } from "svelte-navigator";
    import { user as currentUser, token } from "../stores/auth";
    import api from "../lib/api";

    const params = useParams();
    const navigate = useNavigate();

    let profileUser = null;
    let userPosts = [];
    let loading = true;
    let postsLoading = false;
    let error = null;
    let isFollowing = false;

    // Reactively update when params.id changes
    $: userId = $params.id;
    $: if (userId) {
        loadProfile(userId);
        loadUserPosts(userId);
    }

    async function loadProfile(id) {
        loading = true;
        error = null;
        try {
            const res = await api.get(`/users/${id}`);
            profileUser = res.data.data;
        } catch (err) {
            console.error(err);
            error = "Failed to load profile.";
        } finally {
            loading = false;
        }
    }

    async function loadUserPosts(id) {
        postsLoading = true;
        try {
            const res = await api.get(`/users/${id}/posts`);
            userPosts = res.data.data || [];
        } catch (err) {
            console.error(err);
        } finally {
            postsLoading = false;
        }
    }

    async function followUser() {
        if (!profileUser) return;
        try {
            await api.put(`/users/${profileUser.id}/follow`);
            isFollowing = true;
        } catch (err) {
            console.error(err);
        }
    }

    async function unfollowUser() {
        if (!profileUser) return;
        try {
            await api.put(`/users/${profileUser.id}/unfollow`);
            isFollowing = false;
        } catch (err) {
            console.error(err);
        }
    }
</script>

<div class="max-w-4xl mx-auto py-8 px-4">
    {#if loading}
        <div class="flex justify-center py-10">
            <div
                class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"
            ></div>
        </div>
    {:else if error}
        <div class="text-center text-red-500 py-10">{error}</div>
    {:else if profileUser}
        <div
            class="flex flex-col md:flex-row items-center md:items-start md:space-x-12 mb-12"
        >
            <!-- Avatar -->
            <div class="flex-shrink-0 mb-6 md:mb-0">
                <div
                    class="h-32 w-32 md:h-40 md:w-40 rounded-full bg-gradient-to-tr from-ig-yellow via-ig-primary to-ig-secondary p-[3px]"
                >
                    <div class="bg-white h-full w-full rounded-full p-[3px]">
                        <img
                            src={`https://ui-avatars.com/api/?name=${profileUser.username || "U"}&background=random&size=160`}
                            alt="avatar"
                            class="h-full w-full rounded-full object-cover"
                        />
                    </div>
                </div>
            </div>

            <!-- Info -->
            <div
                class="flex-1 flex flex-col space-y-4 text-center md:text-left"
            >
                <div
                    class="flex flex-col md:flex-row items-center space-y-3 md:space-y-0 md:space-x-6"
                >
                    <h2 class="text-2xl font-light text-gray-800">
                        {profileUser.username}
                    </h2>

                    {#if $currentUser && $currentUser.id !== profileUser.id}
                        {#if isFollowing}
                            <button
                                on:click={unfollowUser}
                                class="px-6 py-1.5 border border-gray-300 rounded font-semibold text-sm"
                                >Unfollow</button
                            >
                        {:else}
                            <button
                                on:click={followUser}
                                class="px-6 py-1.5 bg-ig-blue text-white rounded font-semibold text-sm hover:bg-blue-600"
                                >Follow</button
                            >
                        {/if}
                    {/if}

                    {#if $currentUser && $currentUser.id === profileUser.id}
                        <Link
                            to="/settings/profile"
                            class="px-6 py-1.5 border border-gray-300 rounded font-semibold text-sm text-center"
                        >
                            Edit Profile
                        </Link>
                    {/if}
                </div>

                <div
                    class="flex justify-center md:justify-start space-x-10 text-base"
                >
                    <div>
                        <span class="font-semibold"
                            >{profileUser.posts_count || 0}</span
                        > posts
                    </div>
                    <div>
                        <span class="font-semibold"
                            >{profileUser.followers_count || 0}</span
                        > followers
                    </div>
                    <div>
                        <span class="font-semibold"
                            >{profileUser.following_count || 0}</span
                        > following
                    </div>
                </div>

                <div class="text-sm">
                    <div class="font-semibold">{profileUser.username}</div>
                    <p class="text-gray-600">
                        {profileUser.bio || "No bio yet."}
                    </p>
                </div>
            </div>
        </div>

        <div class="border-t border-gray-200">
            <div
                class="flex justify-center space-x-12 -mt-px text-xs font-semibold tracking-widest text-gray-500 uppercase"
            >
                <button
                    class="border-t border-gray-800 text-gray-800 py-4 flex items-center space-x-1"
                >
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-3 w-3"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                        ><path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            stroke-width="2"
                            d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"
                        /></svg
                    >
                    <span>Posts</span>
                </button>
            </div>

            <!-- Grid -->
            {#if postsLoading}
                <div class="flex justify-center py-10">
                    <div
                        class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"
                    ></div>
                </div>
            {:else if userPosts.length > 0}
                <div class="grid grid-cols-3 gap-1 md:gap-8 pt-4">
                    {#each userPosts as post}
                        <Link
                            to={`/posts/${post.id}`}
                            class="aspect-square bg-gray-50 flex flex-col items-center justify-center text-center p-4 border border-gray-100 hover:bg-gray-100 transition-colors group relative overflow-hidden"
                        >
                            <h3
                                class="font-bold text-sm text-gray-800 line-clamp-2"
                            >
                                {post.title}
                            </h3>
                            <p
                                class="text-[10px] text-gray-500 mt-2 line-clamp-3"
                            >
                                {post.content}
                            </p>

                            <!-- Hover Overlay -->
                            <div
                                class="absolute inset-0 bg-black bg-opacity-20 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
                            >
                                <div class="text-white flex space-x-4">
                                    <!-- Likes count etc if we had them in this list -->
                                    <span class="font-bold">View Post</span>
                                </div>
                            </div>
                        </Link>
                    {/each}
                </div>
            {:else}
                <div class="text-center py-20 text-gray-500">
                    <p class="text-xl font-light">No posts yet</p>
                </div>
            {/if}
        </div>
    {/if}
</div>
