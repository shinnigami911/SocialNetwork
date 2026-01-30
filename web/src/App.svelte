<script>
  import { Router, Link, Route } from "svelte-navigator";
  import { isAuthenticated } from "./stores/auth";
  import Login from "./routes/Login.svelte";
  import Register from "./routes/Register.svelte";
  import Feed from "./routes/Feed.svelte";
  import Profile from "./routes/Profile.svelte";
  import EditProfile from "./routes/EditProfile.svelte";
  import PostDetail from "./routes/PostDetail.svelte";
  import Activate from "./routes/Activate.svelte";
  import Sidebar from "./lib/components/Sidebar.svelte";
  import PrivateRoute from "./lib/components/PrivateRoute.svelte";
</script>

<Router>
  <div class="flex min-h-screen bg-gray-50">
    {#if $isAuthenticated}
      <Sidebar />
    {/if}

    <main class="flex-1 {$isAuthenticated ? 'ml-64' : ''} p-4">
      <Route path="/login" component={Login} />
      <Route path="/register" component={Register} />
      <Route path="/confirm/:token" component={Activate} />
      <PrivateRoute path="/" component={Feed} />
      <PrivateRoute path="/profile/:id" component={Profile} />
      <PrivateRoute path="/settings/profile" component={EditProfile} />
      <PrivateRoute path="/posts/:id" component={PostDetail} />
    </main>
  </div>
</Router>
