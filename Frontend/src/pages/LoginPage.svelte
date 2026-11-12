<script lang="ts">
    import LandingPage from "./LandingPage.svelte";
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import darkColors from "../styles/darkColors/LoginPage.css?url";
    import lightColors from "../styles/lightColors/LoginPage.css?url";

    let currMode = $state("darkMode");
    let currentLoginState = $state(0);
    let toLandingPage = $state(false);

    function validateFirstStageLogin(event:Event){
        event.preventDefault();

        //todo: validate if username exist
        currentLoginState = 1;
    }

    function validateSecondStageLogin(event:Event){

        //validate password
        //recapcha
    }
</script>

<svelte:head>
    <link rel="stylesheet" href="../styles/loginPage.css">
    <link rel="stylesheet" href = {currMode === "darkMode" ? darkColors : lightColors}/>
</svelte:head>

{#if toLandingPage}
    <LandingPage/>
{:else if currentLoginState === 0}
        <section class = "form-container">
        <div class = "login-form">
            <div class = "form-header">
                <button class = "close-btn" onclick={()=>toLandingPage = true}>&times;</button>
                <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
                alt="AyLogo" class = "AyLogo">
            </div>
            <form class = "input-form" id = "firstLoginForm" onsubmit={validateFirstStageLogin}>
                <label for="usernameOrEmailInput" class = "input-label">Username</label>
                <input type="text" placeholder="Enter Username or Email" id = "usernameOrEmailInput" class="input-text">

                <button type="submit" class = "form-btn">Next</button>
                <span class = "error-message" id = "errorMessage"></span>
            </form>
        </div>
    </section>
{:else if currentLoginState === 1}
        <section class = "form-container">
        <div class = "login-form">
            <div class = "form-header">
                <button class = "close-btn" onclick={()=>toLandingPage = true}>&times;</button>
                <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
                alt="AyLogo" class = "AyLogo">
            </div>
            <form class = "input-form" id = "firstLoginForm" onsubmit={validateFirstStageLogin}>
                <label for="passwordInput" class = "input-label">Password</label>
                <input type="text" placeholder="Enter Password" id = "passwordInput" class="input-text">

                <button type="submit" class = "form-btn">Next</button>
                <span class = "error-message" id = "errorMessage"></span>
            </form>
        </div>
    </section>
{/if}