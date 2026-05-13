# AGENTS.md - Frontend

## Project Overview
- a safe paste service with two mode( with password or not) and using pure js css html and go templ

## Core Principles (Always Follow)
- making ui an ux simple but good for fast using.
- if ai and arch have problme you can change all frontend code and making a md file to tell what did you change in arch(when you change arch).


## Tech Stack
- Language: html, css, vanila js , go templates
- Styling: pure css

## Project Structure
- /templates/ : template folder for golang


## Coding Standards
**Always:**
- Component files: kebab-case (`user-profile.tsx`)
- Component names: PascalCase
- Max 150-200 lines per component when possible
- Use `cn()` utility for conditional Tailwind classes
- Proper TypeScript typing for all props and states
- Follow accessibility best practices
- Mobile-first responsive design

**Never:**

- using third party lib in js for crypto or anything
- using tailwind or any css packages.


## Component Creation Rules
1. Make it responsive by default

## Architecture Preferences
- Keep UI components dumb/presentational when possible
