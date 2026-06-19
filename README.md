# go127-structliteral-example

An example of the **extended field selectors in struct literals** in Go 1.27.

A key in a struct literal may now be any valid field selector for the struct
type, not just a top-level field name. In particular, promoted (embedded) field
names can be used directly as keys (proposal #9859).

Previously you had to initialize an embedded field with a nested literal
(`Base: Base{...}`). Now you can write `ID:` / `Name:` flatly.

```sh
go run .
# => {Base:{ID:1 Name:mattn} Age:40}
```
