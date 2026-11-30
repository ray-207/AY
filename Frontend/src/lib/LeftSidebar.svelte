<script lang="ts">
    import "../styles/leftSidebar.css"
    import LightColors from "../styles/lightColors/LeftSidebar.css?url";
    import DarkColors from "../styles/darkColors/LeftSidebar.css?url";
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import defaultProfile from "../assets/defaultUserProfile.png";

    import { onMount } from "svelte";
    import { getCookie } from "./Cookie";

    let { currMode }: {
        currMode: "darkMode" | "lightMode";
    } = $props();

    interface userProfile{
        username: string;
        first_name: string;
        last_name: string;
        email: string;
        date_of_birth: string;
    }
    let currentUser = $state<userProfile | null>(null);
    onMount(() =>{
        currentUser = getCookie("userData");
    });

</script>

<svelte:head>
    <link rel="stylesheet" href={currMode === "lightMode" ? LightColors : DarkColors}>
</svelte:head>

<section class = "left-sidebar">
    <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo} alt="AyLogo" class = "ayLogoSidebar">

    <button class = "leftSidebarBtn" onclick={() => window.location.hash = "/"}>Home</button>
    <button class = "leftSidebarBtn" onclick={() => window.location.hash = "/explore"}>Explore</button>
    <button class = "leftSidebarBtn">Notification</button>
    <button class = "leftSidebarBtn">Messages</button>
    <button class = "leftSidebarBtn">AyAI</button>
    <button class = "leftSidebarBtn">BookMarks</button>
    <button class = "leftSidebarBtn">Comunities</button>
    <button class = "leftSidebarBtn">Verified Orgs</button>
    <button class = "leftSidebarBtn">Profile</button>
    <button class = "leftSidebarBtn">More</button>
    <button class = "leftSidebarPostBtn">Post</button>

    <div class = "leftSidebarUser">
        <img class = "userProfile" src={defaultProfile} alt="userProfile">
        <div class = "usernameAndEmail">
            <span class = "usernameDisplay">{currentUser?.username}</span>
            <span class = "emailDisplay">{currentUser?.email}</span>
        </div>
        <button class = "userInfo">...</button>
    </div>
</section>