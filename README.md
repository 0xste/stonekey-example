# stonekey-example

Services running on [Stonekey](https://github.com/0xste/stonekey). Each folder in [`.stonekey/`](.stonekey) is one, and has the service's name:

- [`hello`](.stonekey/hello): the smallest one, the platform's own web server.
- [`greeter`](.stonekey/greeter): a small Go program. Its [code](greeter) is tested, built and signed by Stonekey's workflow.

`values.yaml` says what runs, on which chart. Its `placement.providers` and the folders next to it say where: both run in acceptance, on a laptop. [`CODEOWNERS`](CODEOWNERS) says who owns it.

Check a service, with a checkout of Stonekey next to this one:

```bash
../stonekey/platform/render/validate.sh .stonekey/hello
```
