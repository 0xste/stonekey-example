# stonekey-example

The smallest service on [Stonekey](https://github.com/0xste/stonekey): one web server, running on every cluster it belongs on.

- `catalog-info.yaml`: its name and repository
- `deploy/base/values.yaml`: what it runs
- `CODEOWNERS`: who owns it

Check it, with a checkout of Stonekey next to this one:

```bash
../stonekey/platform/render/validate.sh .
```
