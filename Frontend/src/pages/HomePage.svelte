<script lang="ts">
    import "../styles/homePage.css"
    import LeftSidebar from "../lib/LeftSidebar.svelte";
    import LightColors from "../styles/lightColors/HomePage.css?url"
    import DarkColors from "../styles/darkColors/HomePage.css?url"

    let currMode = $state<"lightMode" | "darkMode">("darkMode");

    let test = true;
</script>

<svelte:head>
    <link rel="stylesheet" href={currMode === "darkMode" ? DarkColors : LightColors}>
</svelte:head>

{#if test}
    <LeftSidebar currMode = {currMode}/>
{/if}
