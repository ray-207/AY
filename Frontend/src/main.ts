import { mount } from 'svelte'
import LandingPage from './pages/LandingPage.svelte'
import "./styles/landingPage.css"
import "./styles/registerPage.css"
import "./styles/loginPage.css"

const app = mount(LandingPage, {
  target: document.getElementById('app')!,
})

export default app