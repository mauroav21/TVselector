# Frontend Design System — Netflix × Apple

## Philosophy

Combine Netflix's cinematic boldness with Apple's precision and restraint. The interface should feel immersive like a streaming platform but refined like a premium product. Every element earns its place; nothing decorative without purpose.

## Core Principles

1. **Content first** — The media (posters, titles) is the hero. UI chrome stays invisible until needed.
2. **Dark immersion** — Deep blacks create depth. Cards and surfaces float on layers of shadow.
3. **Restrained color** — One accent (red) used sparingly for CTAs and active states. Everything else is grayscale.
4. **Motion with intent** — Hover effects reveal actions. Transitions are quick (150–300ms) and ease-out.
5. **Generous whitespace** — Apple-style breathing room. Never crowd elements.

## Color Palette

| Token | Value | Usage |
|-------|-------|-------|
| `bg-page` | `#0a0a0a` to `#141414` | Page background (gradient subtle) |
| `bg-surface` | `#1a1a2e` / `#1f1f1f` | Cards, panels, dropdowns |
| `bg-elevated` | `white/5` to `white/10` | Inputs, hover states, glass panels |
| `border` | `white/5` to `white/10` | Subtle separation, never heavy |
| `text-primary` | `#ffffff` | Titles, important text |
| `text-secondary` | `#a3a3a3` (gray-400) | Labels, descriptions |
| `text-muted` | `#6b7280` (gray-500/600) | Placeholders, disabled |
| `accent` | `#e50914` | Primary CTA, active filters, focus rings |
| `accent-hover` | `#f40612` | Accent on hover/press |
| `success` | `green-600` | "Visto" status |
| `warning` | `yellow-500` | "Pendiente" status |
| `rating` | `yellow-400` | Star ratings |

## Typography

- Font family: system sans-serif stack (`-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif`)
- Headings: `font-bold` or `font-black`, tight tracking (`tracking-tight`)
- Body text: `text-sm` (14px) default, `text-xs` for labels/badges
- Line clamp on titles: `line-clamp-2` max
- No ALL-CAPS except for tiny badges/labels (`text-[10px] uppercase tracking-wider`)

## Spacing & Layout

- Page max-width: `max-w-7xl` with `px-4 sm:px-6 lg:px-8`
- Section gaps: `mb-8` between major sections
- Card grid: `gap-5` between cards
- Inner card padding: `p-3` to `p-4`
- Responsive grid: 2 cols mobile → 3–4 tablet → 5–6 desktop

## Components

### Cards (Media Items)
- Rounded: `rounded-lg` (not too rounded, not sharp)
- Background: `bg-[#1f1f1f]`
- Shadow: `shadow-md shadow-black/40`, intensifies on hover (`shadow-xl shadow-black/60`)
- Hover: Scale up subtly (`hover:scale-[1.03]`), poster zooms (`group-hover:scale-105`)
- Aspect ratio: `aspect-[2/3]` for posters
- Actions (delete) appear only on hover with `opacity-0 group-hover:opacity-100`
- Gradient overlay on poster hover: `bg-gradient-to-t from-black/80 via-transparent`

### Buttons
- Primary (CTA): `bg-[#e50914]` with red glow shadow (`shadow-lg shadow-[#e50914]/20`)
- Secondary: `bg-white/5 border border-white/10` with hover `bg-white/10`
- Filter pills: `rounded-full px-3.5 py-1.5`, active = red with glow, inactive = ghost
- Transition: `transition-all duration-200`
- Never use raw browser-default buttons

### Inputs
- Style: `rounded-xl border border-white/10 bg-white/5`
- Padding: `px-4 py-3`
- Focus: `focus:border-[#e50914] focus:ring-2 focus:ring-[#e50914]/30`
- Placeholder color: `placeholder-gray-600`
- Always pair with a left icon when possible (search, email, lock)

### Panels / Containers
- Glass-morphism: `bg-[#1a1a2e]/60 backdrop-blur-sm border border-white/5 rounded-xl`
- Use for filter bars, search result dropdowns, auth cards

### Header / Navbar
- Sticky: `sticky top-0 z-40`
- Background: `bg-[#141414]/95 backdrop-blur-sm border-b border-white/5`
- Logo: "TV" in red + "Selector" in white, `text-2xl md:text-3xl font-bold`

### Empty States
- Center with flex column
- Icon (muted, 16×16 or larger) + descriptive text + hint text in gray-600
- No aggressive colors

### Dropdowns / Overlays
- `rounded-xl border border-white/10 bg-[#1a1a2e] shadow-2xl shadow-black/50 backdrop-blur-md`
- Items: `hover:bg-white/5` with subtle border separator `border-b border-white/5`

## Motion & Transitions

- Default: `transition-all duration-200 ease-out`
- Cards: `transition-all duration-300 ease-out` (slightly slower for the scale effect)
- Opacity reveals: `transition-opacity duration-200`
- Never use bounce or spring — keep it crisp

## Accessibility

- All interactive elements must have `focus:outline-none focus:ring-2 focus:ring-[#e50914]`
- Use `aria-label` on icon-only buttons
- Color is never the only indicator — always pair with text or icon
- Minimum tap target: 44×44px for mobile (use padding to achieve)

## Do NOT

- Use heavy borders or outlines — prefer shadows and subtle border-white/5
- Use bright backgrounds — nothing lighter than `#1f1f1f` for surfaces
- Use large border-radius on cards (no `rounded-3xl` on cards, only on pills and inputs)
- Show all actions at once — reveal on hover/focus
- Use CSS gradients as backgrounds for the whole page (only subtle glow accents via positioned divs with blur)
- Use `!important` or inline styles
