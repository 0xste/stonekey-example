# stonekey-example

Services running on [Stonekey](https://github.com/0xste/stonekey), one folder each:

- [`hello`](hello): the smallest one, the platform's own web server. Two files.
- [`greeter`](greeter): a small Go program, tested, built and signed by Stonekey's workflow. Not deployed yet.

In a service's folder:

- `catalog-info.yaml`: its name and repository
- `deploy/base/values.yaml`: what it runs, on which chart
- [`CODEOWNERS`](CODEOWNERS), for the whole repository: who owns it

Check a service, with a checkout of Stonekey next to this one:

```bash
../stonekey/platform/render/validate.sh hello
```
