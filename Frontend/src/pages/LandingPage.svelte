<script lang="ts">
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import RegisterPage from "./RegisterPage.svelte";
    import LoginPage from "./LoginPage.svelte";
    import darkColors from "../styles/darkColors/LandingPage.css?url";
    import lightColors from "../styles/lightColors/LandingPage.css?url";

    let currMode = $state("darkMode");
    let toRegisterPage = $state(false);
    let toLoginPage = $state(false);
</script>

<svelte:head>
    <link rel="stylesheet" href="../landingPage.css">
    <link rel="stylesheet" href={currMode === "darkMode" ? darkColors : lightColors}/>
</svelte:head>

{#if toRegisterPage}
    <RegisterPage />
{:else if toLoginPage}
    <LoginPage/>
{:else}
    <main class = "main-section">
        <section class = "logo-section">
            <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
             alt="AyLogo">
        </section>
        <section class = "hero-section">
            <h1 class = "hero-title">Happening Now</h1>
        
            <h3 class="hero-subtitle">Join today.</h3>
            <span class="hero-description">Connect, share, engage</span>

            <span class ="auth-description">Don't have account?</span>
            <button onclick={()=> toRegisterPage = true} class = "register-btn">Create Account</button>

            <span class = "terms-and-condition">
                by signing up, you agree to the Terms of Service and Privacy Policy, including Cookie Use
            </span>

            <span class ="auth-description">Already Have an account?</span>
            <button onclick={()=> toLoginPage = true} class = "login-btn">Sign in</button>
        </section>
    </main>    
{/if}