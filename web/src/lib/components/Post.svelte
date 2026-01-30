<script>
    import { formatDistanceToNow } from "date-fns";
    import { Link } from "svelte-navigator";
    // Props: post object
    export let post;

    function formatDate(dateString) {
        if (!dateString) return "";
        return formatDistanceToNow(new Date(dateString), { addSuffix: true });
    }
</script>

<div class="bg-white border border-gray-200 rounded-sm mb-6 max-w-xl mx-auto">
    <!-- Header -->
    <div class="flex items-center p-3">
        <div class="flex items-center flex-1">
            <div
                class="h-8 w-8 rounded-full bg-gradient-to-tr from-ig-yellow via-ig-primary to-ig-secondary p-[2px]"
            >
                <div class="bg-white h-full w-full rounded-full p-[2px]">
                    <!-- Avatar Placeholder -->
                    <img
                        src={`https://ui-avatars.com/api/?name=${post.user?.username || "U"}&background=random`}
                        alt="avatar"
                        class="h-full w-full rounded-full object-cover"
                    />
                </div>
            </div>
            <Link
                to={`/profile/${post.userID}`}
                class="ml-3 font-semibold text-sm hover:underline"
            >
                {post.user?.username || "Unknown User"}
            </Link>
        </div>
        <button class="text-gray-500 hover:text-gray-700">
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-5 w-5"
                viewBox="0 0 20 20"
                fill="currentColor"
            >
                <path
                    d="M6 10a2 2 0 11-4 0 2 2 0 014 0zM12 10a2 2 0 11-4 0 2 2 0 014 0zM16 12a2 2 0 100-4 2 2 0 000 4z"
                />
            </svg>
        </button>
    </div>

    <!-- Content (Image/Text) -->
    <!-- Since the backend currently only has 'content' (text) and no image URL explicitly in Post struct shown in swagger so far (Wait, swagger definitions.domain.Post shows content string). 
       Assuming content is just text for now. If it was an image app, we'd expect an image URL. 
       Let's stick to text for now or placeholder image if content looks like URL? 
       Let's display content as caption/text body. -->

    <Link
        to={`/posts/${post.id}`}
        class="block transition-all hover:bg-gray-50 active:bg-gray-100"
    >
        <div class="px-4 py-2">
            <h3 class="font-bold text-gray-900 mb-1">{post.title}</h3>
            <p class="text-gray-800 text-base line-clamp-3">{post.content}</p>
        </div>
    </Link>

    <!-- Actions -->
    <div class="p-3">
        <div class="flex items-center space-x-4 mb-2">
            <button class="text-gray-800 hover:text-gray-600 transition-colors">
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-7 w-7"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                >
                    <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="1.5"
                        d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"
                    />
                </svg>
            </button>
            <button class="text-gray-800 hover:text-gray-600 transition-colors">
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-7 w-7"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                >
                    <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="1.5"
                        d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
                    />
                </svg>
            </button>
            <button class="text-gray-800 hover:text-gray-600 transition-colors">
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-7 w-7"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                >
                    <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="1.5"
                        d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8"
                    />
                </svg>
            </button>
        </div>
        <div class="font-semibold text-sm mb-1">
            {post.likes_count || 0} likes
        </div>
        <Link
            to={`/posts/${post.id}`}
            class="text-gray-500 text-sm mb-1 block hover:underline"
        >
            View all {post.comments_count || 0} comments
        </Link>
        <div class="text-xs text-gray-500 uppercase tracking-wide">
            {formatDate(post.created_at || post.createdAt)}
        </div>
    </div>

    <!-- Comments Section (Simplified) -->
    <div class="px-3 pb-3 border-t border-gray-100 pt-2">
        <form class="flex items-center">
            <input
                type="text"
                placeholder="Add a comment..."
                class="flex-1 text-sm border-none focus:ring-0 outline-none"
            />
            <button
                class="text-ig-blue font-semibold text-sm disabled:opacity-50"
                disabled>Post</button
            >
        </form>
    </div>
</div>
