# Releasing

Pull requests and pushes to `main` run `go test ./...`. A pull request has one change-type label: `security`, `feature`, `fix`, `docs`, `test`, `deps`, or `chore`. Create those labels on the repository. The pull request check fails otherwise, and it reruns when the labels change. Other labels can sit alongside that one.

On `main`, with a clean working tree:

```bash
scripts/tagbump
```

The script lists the merged pull requests since the previous tag, then asks for `patch`, `minor`, or `major`. A note is the pull request title linked to that pull request, under the heading for its label. The tag is lightweight. With no tags yet, the count starts at `v0.0.0`.

Push `main` and the tag. The script prints the exact command. Woodpecker runs the tests again and opens a GitHub release with those notes. The module is installed from the tag. There is no package registry publish.

The release pipeline needs a `github_token` secret in Woodpecker that can read pull requests and create releases.
