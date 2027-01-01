# stonekey-example

Services running on [Stonekey](https://github.com/0xste/stonekey). Each folder in [`.stonekey/`](.stonekey) is one, and has the service's name:

- [`hello`](.stonekey/hello): the smallest one, the platform's own web server. One file.
- [`greeter`](.stonekey/greeter): a small Go program. Its [code](greeter) is tested, built and signed by Stonekey's workflow.

`values.yaml` says what runs, on which chart. [`CODEOWNERS`](CODEOWNERS) says who owns it.

Check a service, with a checkout of Stonekey next to this one:

```bash
../stonekey/platform/render/validate.sh .stonekey/hello
```
