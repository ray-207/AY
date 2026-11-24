<script lang="ts">
    import { storeCookie } from "../lib/Cookie";
    import LandingPage from "./LandingPage.svelte";
    import HomePage from "./HomePage.svelte";
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import darkColors from "../styles/darkColors/LoginPage.css?url";
    import lightColors from "../styles/lightColors/LoginPage.css?url";
    import { apiFetch, setAccessToken } from "../api/apiFetch";

    let currMode = $state("darkMode");
    let currentLoginState = $state(0);
    let toLandingPage = $state(false);
    let toHomePage = $state(false);

    let currUsername = $state("");
    let currPassword = $state("");

    interface loginResponse{
        username: string;
        first_name: string;
        last_name: string;
        date_of_birth: string;
        email: string;
        token: string;
        expires_in: number;
    }
    let currUser = $state<loginResponse | null>(null);

    async function validateUsernamePassword(){
        let errorMesange = document.getElementById("errorMessage") as HTMLElement;
        errorMesange.textContent = "";

        try{
            const response = await apiFetch(
                "/api/users/login",
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: JSON.stringify({
                        username: currUsername,
                        password: currPassword
                    })
                }
            )
            
            if(!response.ok){
                const errrorText = (await response.text()).trim();
                errorMesange.textContent = errrorText;
                console.error(errrorText);
                return null;
            }    

            const data: loginResponse = await response.json();
            return data;
        }catch(err){
            errorMesange.textContent = String(err);
            console.error(err);
        }
        return null;
    }

    function validateFirstStageLogin(event:Event){
        event.preventDefault();

        let username = document.getElementById("usernameInput") as HTMLInputElement;
        let errorMessage = document.getElementById("errorMessage") as HTMLElement;
        errorMessage.textContent = "";
        
        if(username.value.trim() === ""){
            errorMessage.textContent = "Enter username!";
            console.error("empty username input");
            return;
        }

        currUsername = username.value.trim();
        currentLoginState = 1;
    }

    async function validateSecondStageLogin(event:Event){
        event.preventDefault();

        let errorMessage = document.getElementById("errorMessage") as HTMLElement;
        errorMessage.style.color = "rgb(227, 50, 50)";
        errorMessage.textContent = "";
        let password = document.getElementById("passwordInput") as HTMLInputElement;

        if(password.value.trim() === ""){
            errorMessage.textContent = "Enter Password!";
            console.error("password not filled!");
            return;
        }

        currPassword = password.value.trim();
        let loginResponse = await validateUsernamePassword();
        if(loginResponse){
            currUser = loginResponse;

            setAccessToken(loginResponse.token);

            storeCookie("userData", {
                username: loginResponse.username,
                first_name: loginResponse.first_name,
                last_name: loginResponse.last_name,
                email: loginResponse.email,
                date_of_birth: loginResponse.date_of_birth
            });

            errorMessage.style.color = "green";
            errorMessage.textContent = "Welcome " + currUsername + "!";
            toHomePage = true;
        }
    }
</script>

<svelte:head>
    <link rel="stylesheet" href="../styles/loginPage.css">
    <link rel="stylesheet" href = {currMode === "darkMode" ? darkColors : lightColors}/>
</svelte:head>

{#if toLandingPage}
    <LandingPage/>
{:else if toHomePage}
    <HomePage/>
{:else if currentLoginState === 0}
        <section class = "form-container">
        <div class = "login-form">
            <div class = "form-header">
                <button class = "close-btn" onclick={()=>toLandingPage = true}>&times;</button>
                <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
                alt="AyLogo" class = "AyLogo">
            </div>
            <form class = "input-form" id = "firstLoginForm" onsubmit={validateFirstStageLogin}>
                <label for="usernameInput" class = "input-label">Username</label>
                <input type="text" placeholder="Enter Username" id = "usernameInput" class="input-text">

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
            <form class = "input-form" id = "secondLoginForm" onsubmit={validateSecondStageLogin}>
                <label for="passwordInput" class = "input-label">Password</label>
                <input type="password" placeholder="Enter Password" id = "passwordInput" class="input-text">

                <button type="submit" class = "form-btn">Next</button>
                <span class = "error-message" id = "errorMessage"></span>
            </form>
        </div>
    </section>
{/if}