## Git & Commit Conventions

- Never run `git commit`, `git merge`, `git checkout`, or `git push` unless explicitly requested; only suggest the commit message.
- Use Conventional Commits: `<type>(<scope>): <short imperative summary>` (e.g., `feat(scanner): filter eligible inbox audio files`).
- Allowed types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`.
- Keep the subject line under 72 characters, lowercase, with no trailing period.
- Merge feature branches with `git merge --no-ff` to preserve branch history.
