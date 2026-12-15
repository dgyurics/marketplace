# Contributing to Marketly

Thanks for helping improve Marketly! Bug reports, documentation, testing, and code are all welcome.

## Before you start

Search the existing issues and pull requests before opening a new one. For a significant change, open an issue first to discuss the problem and approach. For a bug report, include steps to reproduce, expected and actual behavior, and relevant logs with secrets removed.

## Development setup

Follow the [local development guide](deploy/local/readme.md) to install the prerequisites and run Marketly. The repository uses Go for the backend and Vue and TypeScript for the frontend.

## Making changes

1. Fork the repository and create a branch for your change.
2. Keep the change focused and follow the existing code and UI conventions.
3. Add or update tests when they help cover behavior or a regression. Format Go changes with `gofmt`.
4. Run the checks relevant to your change:

   ```sh
   go test ./...
   cd web
   npm run lint
   npm run build
   ```

   Repository tests require a running PostgreSQL database; see [repositories/readme.md](repositories/readme.md). Documentation-only changes do not need application tests.
5. Open a pull request against `main`. Describe the problem, your change, and the checks you ran. Include screenshots for visible UI changes and link any related issue.

Please do not commit credentials, private keys, local environment files, or customer data. For sensitive security issues, contact the maintainer privately instead of opening a public issue.

By contributing, you agree that your contribution will be made available under the project's [MIT license](LICENSE).
