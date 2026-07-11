### Task 1: Initialize Wails Project

**Files:**
- Create: All Wails project scaffold files
- Modify: `wails.json`, `go.mod`

**Goal:** A running Wails + React skeleton app with `wails dev` working.

- [ ] **Step 1: Initialize Wails project with React template**

Run: `cd /mnt/c/dev/GitHub/dmuler && wails init -name dmuler -template react-ts`

Expected: Scaffolds project with `wails.json`, `ui/` directory with React files, `main.go`

- [ ] **Step 2: Install Go dependencies**

Run: `cd /mnt/c/dev/GitHub/dmuler && go mod init github.com/dmuler/dmuler && go get github.com/wailsapp/wails/v2@latest`

Expected: `go.mod` created with Wails dependency

- [ ] **Step 3: Install frontend dependencies**

Run: `cd /mnt/c/dev/GitHub/dmuler/ui && npm install && npm install -D tailwindcss postcss autoprefixer`

Expected: `node_modules/` and TailwindCSS configured

- [ ] **Step 4: Initialize TailwindCSS**

Run: `cd /mnt/c/dev/GitHub/dmuler/ui && npx tailwindcss init -p`

Expected: `tailwind.config.js` and `postcss.config.js` created

- [ ] **Step 5: Configure TailwindCSS content paths**

Modify: `ui/tailwind.config.js` — set `content: ["./src/**/*.{js,jsx,ts,tsx}", "../index.html"]`

- [ ] **Step 6: Add Tailwind directives to CSS**

Create: `ui/src/styles/globals.css`
```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

- [ ] **Step 7: Verify dev server works**

Run: `cd /mnt/c/dev/GitHub/dmuler && wails dev`

Expected: Browser opens with default Wails template, no console errors

- [ ] **Step 8: Commit**

```bash
git add -A && git commit -m "feat: initialize Wails + React project scaffold
```

---

