# ISO BPMS Brand Guidelines

This directory contains the official brand assets and guidelines for ISO BPMS (by NetADX AI). All visual communication should follow these standards to maintain brand consistency.

## Brand Assets Structure

```
brand-assets/
├── logo/             # Logo files in various formats and variations
├── colors/           # Color palette definitions and swatches
├── templates/        # Templates for common design needs
│   └── svg/          # SVG templates with proper structure
└── README.md         # This file
```

## Brand Identity

### Product Name

- **Full name:** ISO BPMS
- **Parent brand:** NetADX AI
- **Domain:** app.isobpms.com
- **Tagline:** Metadata-Driven Business Process Management

### Logo

The ISO BPMS logo combines the NetADX brand identity with process management iconography. It uses the parent brand's navy/green palette with a workflow-inspired mark.

- **Clear Space**: Maintain clear space around the logo equal to the height of the "I" in all directions
- **Minimum Size**: 24px height for digital, 0.25" for print
- **Do Not**:
  - Stretch or distort the logo
  - Apply effects such as shadows or outlines
  - Change the logo colors outside approved variations
  - Place on backgrounds with insufficient contrast

### Color Palette

#### Primary Colors (inherited from NetADX AI)

| Color Name      | Hex Code | RGB Value         | Usage                                    |
|-----------------|----------|-------------------|------------------------------------------|
| Primary Navy    | #132f5e  | RGB(19, 47, 94)   | Main brand color, headers, primary actions |
| Primary Green   | #7bc03b  | RGB(123, 192, 59) | Success states, CTAs, active indicators  |

#### Product Colors (ISO BPMS specific)

| Color Name      | Hex Code | RGB Value          | Usage                                   |
|-----------------|----------|--------------------|-----------------------------------------|
| Accent Indigo   | #4f46e5  | RGB(79, 70, 229)   | Interactive elements, links, focus rings |
| Accent Hover    | #4338ca  | RGB(67, 56, 202)   | Hover state for interactive elements     |
| Dark BG         | #1a1a2e  | RGB(26, 26, 46)    | Dark theme background                   |
| Light BG        | #ffffff  | RGB(255, 255, 255) | Light theme background                  |

#### Status Colors

| Color Name | Hex Code | Usage              |
|------------|----------|--------------------|
| Success    | #10b981  | Completed, approved |
| Warning    | #f59e0b  | Pending, attention  |
| Danger     | #ef4444  | Errors, rejected    |
| Info       | #3b82f6  | Informational       |

#### Supporting Colors

| Color Name      | Hex Code | Usage                        |
|-----------------|----------|------------------------------|
| Text Dark       | #1a1a1a  | Primary text (light theme)   |
| Text Light      | #e2e8f0  | Primary text (dark theme)    |
| Text Muted      | #6b7280  | Secondary text               |
| Border          | #e5e7eb  | Borders (light theme)        |
| Border Dark     | #374151  | Borders (dark theme)         |
| Card BG         | #f9fafb  | Card backgrounds (light)     |
| Sidebar BG      | #f3f4f6  | Sidebar background (light)   |

#### Gradients

| Gradient Name          | Definition                         | Usage                   |
|------------------------|------------------------------------|-------------------------|
| Brand Primary          | Linear 135deg #132f5e to #7bc03b   | Hero areas, branding    |
| Brand Background       | Linear 135deg #1e293b to #132f5e   | Dark backgrounds, cards |
| Success                | Linear 135deg #7bc03b to #22c55e   | Success indicators      |
| Process Flow           | Linear 90deg #132f5e to #4f46e5    | Workflow visuals        |

### Typography

| Font Role  | Font Family    | Weights                    | Usage                         |
|------------|----------------|----------------------------|-------------------------------|
| Headings   | Inter          | Bold (700), Semi-Bold (600)| Page titles, section headings |
| Body Text  | Inter          | Regular (400), Light (300) | General content, paragraphs   |
| Code       | JetBrains Mono | Regular (400)              | Code, technical content       |
| UI         | system-ui      | Regular (400), Medium (500)| Buttons, labels, inputs       |

## SVG Guidelines

1. Validate all SVGs with an XML parser before committing
2. Ensure proper XML structure with matched opening and closing tags
3. Use proper entity references in text elements
4. Include appropriate metadata in all SVG files
5. Use only official brand colors: #132f5e (navy), #7bc03b (green), #4f46e5 (accent)

## Usage Guidelines

### Digital Applications

- Use SVG format when possible for all digital applications
- Maintain consistent padding and spacing
- Follow accessibility guidelines for color contrast (WCAG AA minimum)
- Dark/light theme must both use semantic CSS variables

### Naming Convention

```
bpms-[asset-type]-[variant]-[size].[format]
```

Example: `bpms-logo-full-512.svg`

## Relationship to NetADX AI Brand

ISO BPMS is a product of NetADX AI. The parent brand's navy (#132f5e) and green (#7bc03b) are used as the primary palette. The product extends this with accent indigo (#4f46e5) for interactive UI elements, creating a distinct but cohesive product identity.

---

**Note**: Brand assets are proprietary to NETADX AI TECHNOLOGY COMPANY LIMITED. Colors verified from the NetADX AI brand kit.
