# Hub Design

## Purpose

This document is the top-level visual design reference for Hub.

It records the default visual language the product should follow unless a later
design document overrides a specific area with more detailed guidance.

## Design Direction

Hub should feel calm, editorial, and strict.

The visual system should avoid playful SaaS softness. The intended tone is more
structured and architectural: clear hierarchy, sharp edges, restrained color use,
and typography that gives the interface a more intentional character.

## Foundations

### Primary Color

- Primary brand color: `oklch(0.2736 0.0644 152.55)`

Usage guidance:

- Use this as the main accent and action color.
- Keep the rest of the palette restrained so the primary color carries weight.
- Prefer strong contrast and avoid washed-out variants unless there is a clear
  accessibility or hierarchy need.

### Typography

- Heading font: `Playfair Display`
- Body font: `Noto Sans`

Usage guidance:

- Use `Playfair Display` for page titles, major section headings, and other
  moments where product character matters.
- Use `Noto Sans` for body copy, labels, controls, tables, and operational UI.
- Do not overuse decorative typography in dense workflow screens; preserve the
  serif font for hierarchy, not for every text element.

### Shape Language

- Default corner radius: none

Usage guidance:

- Prefer square corners across buttons, inputs, cards, dialogs, and containers.
- Avoid soft rounded UI treatment.
- If a component library introduces rounding by default, override it rather than
  adapting the rest of the design to match.

## `shadcn/ui` Baseline

Use the following command as the reference starting point for a project setup in
this visual direction:

```bash
pnpm dlx shadcn@latest init --preset b4rwYhcTcO --base base --template vite
```

This command is a setup reference, not a substitute for repo-specific design and
implementation decisions.

## Implementation Expectations

When the frontend is created, implementation should preserve these rules:

- Theme tokens should encode the primary color directly.
- Typography setup should make `Playfair Display` and `Noto Sans` available as
  first-class app fonts.
- Component defaults should remove rounding globally where practical.
- `shadcn/ui` components should be adapted to Hub's visual language rather than
  used with untouched defaults.

## Near-Term Follow-Ups

As the UI takes shape, follow-up docs may be needed for:

- full token definitions
- light and dark mode palettes
- data-dense admin layout rules
- empty, loading, and error states
- component usage rules for forms, tables, dialogs, and navigation

Those details should be added in focused design docs once the system has enough
real screens to justify them.
