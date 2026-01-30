<script>
  import { Route, useNavigate } from "svelte-navigator";
  import { isAuthenticated } from "../../stores/auth";
  import { onMount } from "svelte";

  export let path;
  export let component;

  const navigate = useNavigate();

  onMount(() => {
    if (!$isAuthenticated) {
      navigate("/login");
    }
  });

  $: if (!$isAuthenticated) {
     navigate("/login");
  }
</script>

{#if $isAuthenticated}
  <Route {path} {component} />
{/if}
