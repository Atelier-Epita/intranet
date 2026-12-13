# Atelier intranet: building with this system

React 19 + Tailwind CSS v4 + react-aria-components, built on Untitled UI. UI copy is French. Components live on `window.Atelier` (loaded from `components/bundle.js`).

## Setup
- Load `components/bundle.css` (it carries every token and utility the components use) and the bundle. No provider is required: French i18n (`i18next`) is initialised inside the bundle, so pass real French strings as children and props.
- Font is Atkinson Hyperlegible (shipped in `fonts/`). Dark mode is `data-theme="dark"` on an ancestor (`dark:` utilities follow it).
- Only the Tailwind classes already compiled into `components/bundle.css` exist. Before using a class, grep that file for `.<class>`; an absent class renders unstyled. Prefer components over raw markup.

## Styling idiom: Tailwind utilities on Untitled UI semantic tokens
Use semantic names, never raw palette colours:
| Family | Classes (all verified in bundle.css) |
|---|---|
| Surface | `bg-primary`, `bg-secondary`, `bg-brand-primary`, `bg-brand-solid`, `bg-error-solid` |
| Text | `text-primary`, `text-secondary`, `text-tertiary`, `text-quaternary`, `text-error-primary` |
| Border / ring | `border-primary`, `border-secondary`, `ring-primary`, `ring-secondary` |
| Shape / depth | `rounded-xl`, `shadow-xs` |
| Type / spacing | `text-sm`, `text-md`, `font-semibold`, `gap-3` |

Component colour props use the same vocabulary: Button `color` = `primary | secondary | tertiary | link-gray | link-color | primary-destructive | secondary-destructive | tertiary-destructive | link-destructive`; Badge/StatusBadge `color`/`tone` = `gray | brand | success | warning | error | blue`.

## Where the truth lives
- `components/bundle.css`: every available class and token (`:root` custom properties for spacing, radius, colours).
- `components/index.d.ts` and `components/<Name>/README.md`: props and usage per component.
- Components are compound where noted (`Table.Header`, `Dropdown.Menu`, `Select.Item`): read the README before composing.

## Build snippet
```jsx
const { Card, Button, Badge, StatCard } = window.Atelier;

<Card
  title="Prochaines réunions"
  description="Les trois prochaines semaines"
  action={<Button color="link-color" size="sm">Voir tout</Button>}
>
  <div className="flex items-center gap-3">
    <Badge color="success">Validé</Badge>
    <span className="text-sm text-secondary">Conseil d'administration, 18 décembre</span>
  </div>
</Card>
```
