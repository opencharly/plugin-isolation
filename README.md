# plugin-isolation

The capability type `isolation`: a boundary around the node, or the means to draw one inside it.

## What it provides

- `type:isolation` — an entry of `need:` or `use:` that names a boundary around a deployment, or the means to draw one inside it.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  isolation: '@github.com/opencharly/plugin-isolation:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-isolation/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
sandbox:
  description: Opens each web page in a sandbox of its own.
  need:
    isolation:
      userns: {}
```

- `userns`: programs in the deployment can make user namespaces, which browser sandboxes and container engines are built on. A container engine also needs the type `device` with `fuse: {}` and `tun: {}`.
- `microvm`: the pod gets a kernel of its own, in a small virtual machine. Commands cannot be run in it from outside.
- Under `need:`, the deployment does not start on a host that cannot give it. Under `use:`, it then starts without it.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-isolation/plugin-isolation/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
