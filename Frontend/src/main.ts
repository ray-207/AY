import { mount } from 'svelte'
import LandingPage from './pages/LandingPage.svelte'
import "./styles/landingPage.css"

const app = mount(LandingPage, {
  target: document.getElementById('app')!,
})

export default app
