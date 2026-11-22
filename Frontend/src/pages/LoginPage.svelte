<script lang="ts">
    import LandingPage from "./LandingPage.svelte";
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import darkColors from "../styles/darkColors/LoginPage.css?url";
    import lightColors from "../styles/lightColors/LoginPage.css?url";

    let currMode = $state("darkMode");
    let currentLoginState = $state(0);
    let toLandingPage = $state(false);

    let currUsername = $state("");
    let currPassword = $state("");

    async function validateUsernamePassword(){
        let errorMesange = document.getElementById("errorMessage") as HTMLElement;
        errorMesange.textContent = "";

        try{
            const response = await fetch(
                "http://localhost:8000/api/users/login",
                {
                    method: "POST",
                    headers: {
                        "content-type": "application/json"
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
                return false;
            }    
        }catch(err){
            errorMesange.textContent = String(err);
            console.error(err);
        }
        return true;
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
            errorMessage.style.color = "green";
            errorMessage.textContent = "Welcome " + currUsername + "!";
            //go to main page
        }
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