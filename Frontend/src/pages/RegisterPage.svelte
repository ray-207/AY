<script lang="ts">
    import LandingPage from "./LandingPage.svelte";
    import darkModeLogo from "../assets/darkMode/AyLogo.png";
    import lightModeLogo from "../assets/lightMode/AyLogo.png";
    import darkColors from "../styles/darkColors/RegisterPage.css?url";
    import lightColors from "../styles/lightColors/RegisterPage.css?url";

    let currMode = $state("darkMode");
    let currentRegistrationState = $state(0);
    let toLandingPage = $state(false);   

    let currFirstName = $state("");
    let currLastName = $state("");
    let currUsername = $state("");

    async function registerUser(){
        try{
            const response = await fetch(
                "http://localhost:8000/api/users/register",
                {
                    method : "POST",
                    headers : {
                        "Content-Type" : "application/json"
                    },
                    body : JSON.stringify({
                        username : currUsername
                    })
                }
            );

            if(!response.ok){
                const errorText = (await response.text()).trim();
                console.error(errorText || "Something Went Wrong");
                return false
            }

            currUsername = "";
        }catch(e){
            console.error(e)
            return false
        }

        return true
    }

    function handleSubmit(event: SubmitEvent){
        event.preventDefault();

        let errorMessage = document.getElementById("errorMessage") as HTMLElement;
        errorMessage.textContent = "";

        let firstNameInput = document.getElementById("firstNameInput") as HTMLInputElement;
        if(firstNameInput.value.trim() === ""){
            errorMessage.textContent = "First name must not be empty!";
            currentRegistrationState = 0;
            throw new Error("First name must not be empty!");
        }
        let lastNameInput = document.getElementById("lastNameInput") as HTMLInputElement;
        let usernameInput = document.getElementById("usernameInput") as HTMLInputElement;
        if(usernameInput.value.trim() === ""){
            errorMessage.textContent = "username must not be empty!";
            currentRegistrationState = 0;
            throw new Error("Username must not be empty!");
        }

        currUsername = usernameInput.value

        //validate the username must be unique

        currentRegistrationState = 1;
    } 

    async function handleSubmit2(event: SubmitEvent){
        event.preventDefault();

        let errorMessage = document.getElementById("errorMessage") as HTMLElement;
        errorMessage.textContent = "";

        let emailInput = document.getElementById("emailInput") as HTMLInputElement;
        let emailValue = emailInput.value.trim();

        if(emailValue === ""){
            errorMessage.textContent = "Please Enter Your Email Address!";
            throw new Error("Email Input is Empty!");
        }
        if(!emailValue.includes("@")){
            errorMessage.textContent = "Invalid Email Input!";
            throw new Error("Invalid Email Input");
        }
        if(!emailValue.endsWith(".com")){
            errorMessage.textContent = "Invalid Email Input!";
            throw new Error("Invalid Email Input");            
        }
        if(emailValue.indexOf("@") === 0 || emailValue.indexOf(".com")-emailValue.indexOf("@") === 1){
            errorMessage.textContent = "Invalid Email Input!";
            throw new Error("Invalid Email Input");
        }

        let dateOfBirth = document.getElementById("dateOfBirth") as HTMLInputElement;

        const thisYear = new Date().getFullYear();
        const birthYear = new Date(dateOfBirth.value).getFullYear();
        if(thisYear-birthYear < 13){
            errorMessage.textContent = "You must be at least 13 Years old!";
            throw new Error("You must be at least 13 years old!");
        }

        let passwordInput = document.getElementById("passwordInput") as HTMLInputElement;
        const passwordInputValue = passwordInput.value.trim();
        if(passwordInputValue === ""){
            errorMessage.textContent = "Please Enter Password!";
            throw new Error("Password was not filled.");
        }
        
        //i dont read anything forbid me to use REGEX
        if(!/[A-Z]/.test(passwordInputValue)){
            errorMessage.textContent = "Password Must Contain Uppercase Letter!";
            throw new Error("Invalid password input!");
        }
        if(!/[a-z]/.test(passwordInputValue)){
            errorMessage.textContent = "Password Must Contain Lowercase Letter!";
            throw new Error("Invalid password input!");
        }
        if(!/[0-9]/.test(passwordInputValue)){
            errorMessage.textContent = "Password Must Contain Numbers!";
            throw new Error("Invalid password input!");
        }
        if(!/[^A-Za-z0-9]/.test(passwordInputValue)){
            errorMessage.textContent = "Password Must Contain Symbol!";
            throw new Error("Invalid password input!");
        }

        let confirmPasswordInput = document.getElementById("confirmPasswordInput") as HTMLInputElement;
        if(passwordInputValue !== confirmPasswordInput.value.trim()){
            errorMessage.textContent = "Password and Confirm Password Does not Match!";
            throw new Error("Password and Confirm Password does not Match!");
        }

        let personalSecurityAnswer = document.getElementById("personalSecurityAnswer") as HTMLInputElement;
        if(personalSecurityAnswer.value.trim() === ""){
            errorMessage.textContent = "Please Answer Personal Security Question!";
            throw new Error("Personal security question has not been answered.");
        }

        let result = await registerUser()
        if(!result){
            errorMessage.textContent = "Registration Failed"
            throw new Error("Failed To Register")
        }
    }
    
    function showPersonalSecurityAnswerInput(text:number){

        let personalSecurityAnswerLabel = document.getElementById("personalSecurityAnswerLabel") as HTMLInputElement;
        let personalSecurityAnswer = document.getElementById("personalSecurityAnswer") as HTMLInputElement;
        if(text === 1){
            personalSecurityAnswerLabel.style.display = "none";
            personalSecurityAnswer.style.display = "none";
            return;
        }        
        personalSecurityAnswerLabel.style.display = "flex";
        personalSecurityAnswer.style.display = "flex";

        if(text === 2){
            personalSecurityAnswerLabel.textContent = "What was the name of your first pet?";
        }else if(text === 3){
            personalSecurityAnswerLabel.textContent = "What city were you born in?";
        }else if(text === 4){
            personalSecurityAnswerLabel.textContent = "What is your favorite video game? ";
        }else if(text === 5){
            personalSecurityAnswerLabel.textContent = "What was the name of your first school?";
        }else if(text === 6){
            personalSecurityAnswerLabel.textContent = "What was your childhood nickname?";
        }
    }
</script>

<svelte:head>
    <link rel="stylesheet" href="../styles/registerPage.css">
    <link rel="stylesheet" href={currMode === "darkMode" ? darkColors : lightColors}/>
</svelte:head>

{#if toLandingPage}
    <LandingPage/>
{:else if currentRegistrationState === 0}
    <section class = "form-container">
        <div class = "register-form">
            <div class = "form-header">
                <button class = "close-btn" onclick={()=>toLandingPage = true}>&times;</button>
                <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
                alt="AyLogo" class = "AyLogo">
            </div>
            <form onsubmit={handleSubmit} class = "input-form" id = "firstRegisterForm">
                <label for="firstNameInput" class = "input-label">First Name</label>
                <input type="text" placeholder = "Enter First Name" id = "firstNameInput" class = "input-text">

                <label for="lastNameInput" class = "input-label">Last Name</label>
                <input type="text" placeholder = "Enter Last Name (optional)" id = "lastNameInput" class = "input-text">

                <label for="usernameInput" class = "input-label">Username</label>
                <input type="text" placeholder="Enter Username" id = "usernameInput" class="input-text">

                <button type="submit" class = "form-btn">Next</button>
                <span class = "error-message" id = "errorMessage"></span>
            </form>
        </div>
    </section>
{:else if currentRegistrationState === 1}
    <section class = "form-container">
        <div class = "register-form">
            <div class = "form-header">
                <button class = "close-btn" onclick={()=>toLandingPage = true}>&times;</button>
                <img src={currMode === "darkMode" ? darkModeLogo : lightModeLogo}
                alt="AyLogo" class = "AyLogo">
            </div>
            <form onsubmit={handleSubmit2} class = "input-form" id = "secondRegisterForm">
                <label for="emailInput" class = "input-label">Email</label>
                <input type="email" placeholder = "someone@domain.com" id = "emailInput" class = "input-text">

                <label for="dateOfBirth" class = "input-label">Date of Birth</label>
                <input type="date" placeholder = "Date Of Birth" id = "dateOfBirth" class = "input-text">

                <label for="genderInput" class = "input-label">Gender</label>
                <select name="gender" id="genderInput" class="input-text">
                    <option value="male" class = "selection-input">male</option>
                    <option value="female" class = selection-input>female</option>
                </select>

                <label for="passwordInput" class = input-label>Enter Password</label>
                <input type="password" class="input-text" id="passwordInput" placeholder="Password">

                <label for="confirmPasswordInput" class = "input-label">Confirm Password</label>
                <input type="password" class = "input-text" id = "confirmPasswordInput" placeholder="Confirm Password">
                
                <label for="personalSecurityInput" class="input-label">Personal Security Question</label>
                <select name="personalSecurity" id="personalSecurityInput" class="input-text" onchange={(e) => showPersonalSecurityAnswerInput(Number(e.currentTarget.value))}>
                    <option value="1" class="selection-input">Please answer one of this question</option>
                    <option value="2" class="selection-input">What was the name of your first pet?</option>
                    <option value="3" class="selection-input">What city were you born in?</option>
                    <option value="4" class="selection-input">What is your favorite video game?</option>
                    <option value="5" class="selection-input">What was the name of your first school?</option>
                    <option value= 6>What was your childhood nickname?</option>
                </select>

                <label for="personalSecurityAnswer" class="input-label" id = "personalSecurityAnswerLabel"></label>
                <input type="text" class="input-text" id="personalSecurityAnswer" placeholder="Enter your answer here!">

                <button type="submit" class = "form-btn">Next</button>
                <span class = "error-message" id = "errorMessage"></span>
            </form>
        </div>
    </section>
{/if}