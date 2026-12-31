# DESIGN.md — plugin-isolation: the type `isolation`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `isolation`, which this repository serves. Its rules have ids of their own,
`D-ISOLATION-<n>`.

**D-ISOLATION-1 The capability type `isolation` is a boundary around the node, or the means to draw one
inside it, with two words: `userns` and `microvm`.** Its words are the contract's, because the venue of a pod
names them too. Under `userns`, programs in the deployment can make user namespaces, which browser sandboxes
and container engines are built on; a container engine also needs `device` with `fuse: {}` and `tun: {}`.
Under `microvm`, the pod gets a kernel of its own in a small virtual machine, and commands cannot be run in
it from outside.

**D-ISOLATION-2 Under `need:`, the deployment does not start on a host that cannot give it; under `use:`, it
then starts without it.**

**D-ISOLATION-3 Under `isolation: microvm` a leased GPU is not grantable, and `device: render` is granted
as a paravirtual GPU.**

**D-ISOLATION-4 An engine that grants `isolation` says which version a right needs, and its action looks for
it and refuses with `unmet` before its first change.**

## Shapes

`schema/isolation.cue` holds `#IsolationType` with its `key`, `need` and `use`; the `key` is the contract's
`#IsolationWord`.
