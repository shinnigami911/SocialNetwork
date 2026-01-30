<script>
  import { Link, useNavigate } from "svelte-navigator";
  import { user, token, isAuthenticated } from "../../stores/auth";

  const navigate = useNavigate();

  function logout() {
    token.set(null);
    user.set(null);
    navigate("/login");
  }
</script>

<aside
  class="w-64 fixed h-full bg-white border-r border-gray-200 z-10 hidden md:flex flex-col"
>
  <div class="p-6">
    <h1
      class="text-3xl font-bold bg-gradient-to-tr from-ig-yellow via-ig-primary to-ig-secondary bg-clip-text text-transparent"
      style="font-family: 'Grand Hotel', cursive;"
    >
      SocialGram
    </h1>
  </div>

  <nav class="flex-1 px-4 space-y-2">
    <Link
      to="/"
      class="flex items-center p-3 text-gray-900 rounded-lg hover:bg-gray-100 transition-colors"
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        class="h-6 w-6 mr-3"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"
        />
      </svg>
      <span class="font-medium">Home</span>
    </Link>

    <Link
      to={`/profile/${$user?.id}`}
      class="flex items-center p-3 text-gray-900 rounded-lg hover:bg-gray-100 transition-colors"
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        class="h-6 w-6 mr-3"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
        />
      </svg>
      <span class="font-medium">Profile</span>
    </Link>

    <!-- Add more links like Messages, Explore here -->
  </nav>

  <div class="p-4 border-t border-gray-200">
    <button
      on:click={logout}
      class="flex items-center w-full p-3 text-red-600 rounded-lg hover:bg-red-50 transition-colors"
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        class="h-6 w-6 mr-3"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"
        />
      </svg>
      <span class="font-medium">Logout</span>
    </button>
  </div>
</aside>
