# Documentation

These are living documents: they describe the app as it is now and change together with it. File names carry no dates; Git keeps the history.

## Where to look

| Document | Answers |
| --- | --- |
| [README](../README.md) | What is this, how do I run it, which settings and endpoints exist? |
| [PRODUCT](../PRODUCT.md) | Who is it for, and which principles guide it? |
| [DESIGN](../DESIGN.md) | What does the interface look like, and which rules keep it consistent? |
| [PRD](prd.md) | What must the app do, and what counts as done? |
| [Roadmap](roadmap.md) | What are we fixing or building next? |
| [Architecture](architecture.md) | How do the parts fit together? |
| [Decisions](decisions.md) | Why is it built this way? |
| [Development](development.md) | How do I change and test it? |
| [Operations](operations.md) | How is it released, monitored, and recovered? |

## When to update

Update the documents in the same pull request as the code.

| Change | Update |
| --- | --- |
| Feature added, changed, or removed | PRD, and the feature list in README |
| Roadmap item started or finished | Roadmap |
| Component, data model, or data flow | Architecture |
| Choice that is costly to reverse or surprising to a reader | Decisions |
| Environment variable or endpoint | README |
| Tooling, tests, or conventions | Development |
| CI, deployment, monitoring, or recovery | Operations |
| Audience, voice, or principles | PRODUCT |
| Colors, type, layout, or shared components | DESIGN |

## Rules

- **One home per fact.** Link to it instead of copying it.
- **Describe the present.** Plans belong in the roadmap, reasons in the decisions.
- **No session notes.** Move lasting knowledge into the right document and leave the rest to the pull request.
- **Do not publish unfixed vulnerabilities.** This repository is public. The roadmap names the work only; reproduction steps stay in `docs/private/`, which Git ignores.
- Write in English.
