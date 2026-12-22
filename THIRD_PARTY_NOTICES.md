# Third-party notices

Chameleon is licensed under the Apache License, Version 2.0. The Chameleon
copyright notice is in [`NOTICE`](NOTICE). The project license terms are in
[`LICENSE`](LICENSE). This file records source attribution for third-party
components and the supplemental notice terms that binary distributions must
carry. The Chameleon copyright and license do not apply to these components.
Each component keeps its own copyright and license. This is a source
attribution record, not legal advice.

## Supported binary targets

The supported CGO-free targets are `darwin/amd64`, `darwin/arm64`,
`linux/amd64`, and `linux/arm64`. All four target closures link the Go runtime
and standard library, Go-vendored packages, and the same nine external Go
modules. The selected module versions are the ones pinned in [`go.mod`](go.mod)
and recorded in each binary's build information. This file does not duplicate
that version inventory.

`github.com/inconshreveable/mousetrap` is a Windows-only Cobra module graph
dependency. It is not in the supported target closures or released binaries.

Binary redistributions must include the applicable module license and notice
copies and the shared Go `LICENSE` and `PATENTS` texts. After selecting one
module license file, stock `go-licenses` v2.0.1 copies that file and sibling
`NOTICE`, `NOTICE.txt`, or `NOTICE.md` files. It does not collect
standard-library texts, `PATENTS` files, or copyright lines that appear only
in source headers. This supplement records those extra attribution items and
file-scoped terms. No generated dependency texts or release archives are
tracked in this repository.

## Module groups

| Module | License | Module files |
| --- | --- | --- |
| `github.com/google/go-github/v93` | BSD-3-Clause | `LICENSE` |
| `github.com/google/go-querystring` | BSD-3-Clause | `LICENSE` |
| `github.com/santhosh-tekuri/jsonschema/v6` | Apache-2.0 | `LICENSE` |
| `github.com/spf13/cobra` | Apache-2.0 | `LICENSE.txt` |
| `github.com/spf13/pflag` | BSD-3-Clause | `LICENSE` |
| `github.com/tailscale/hujson` | BSD-3-Clause | `LICENSE` |
| `go.yaml.in/yaml/v4` | Apache-2.0 with libyaml files under MIT | `LICENSE`, `NOTICE` |
| `golang.org/x/sys` | BSD-3-Clause | `LICENSE`, `PATENTS` |
| `golang.org/x/text` | BSD-3-Clause | `LICENSE`, `PATENTS` |

The module `LICENSE` and `NOTICE` files are the authoritative upstream texts.
Binary redistributions must include the applicable module license and notice
texts. The `golang.org/x/sys` and `golang.org/x/text` `PATENTS` files are
byte-identical to the Go `PATENTS` text in Go 1.27.5.

## Source-header copyrights

The following copyright notices appear in selected Go source headers. They
supplement, and do not replace, the module license files.

- `github.com/google/go-github/v93`: source headers carry
  `// Copyright <year> The go-github AUTHORS. All rights reserved.` for each
  year from 2013 to 2026.
- `github.com/google/go-querystring`:
  `// Copyright 2013 The Go Authors. All rights reserved.`
- `github.com/spf13/cobra`: `// Copyright 2013-2023 The Cobra Authors`
- `github.com/spf13/pflag`: `// Copyright 2009 The Go Authors. All rights reserved.`
- `github.com/tailscale/hujson`:
  `// Copyright (c) 2021 Tailscale Inc & AUTHORS All rights reserved.`
- `go.yaml.in/yaml/v4`: source headers carry
  `// Copyright 2006-2010 Kirill Simonov`,
  `// Copyright 2011-2019 Canonical Ltd`,
  `// Copyright 2025 The go-yaml Project Contributors`, and
  `// Copyright 2026 The go-yaml Project Contributors`.
- `golang.org/x/sys`: source headers carry
  `// Copyright <year> The Go Authors. All rights reserved.` for 2009, 2010
  through 2012, and 2014 through 2026, plus
  `// Copyright 2009,2010 The Go Authors. All rights reserved.`
- `golang.org/x/text`: source headers carry
  `// Copyright <year> The Go Authors. All rights reserved.` for each year from
  2013 to 2018.
- Go runtime, standard library, and Go-vendored packages: source headers carry
  The Go Authors notices dated 2009 through 2026, including
  `// Copyright 2009,2010 The Go Authors. All rights reserved.`,
  `// Copyright 2009-2010 The Go Authors. All rights reserved.`, and
  parenthesized `(c)` forms for 2016, 2017, 2019, and 2021. Go-vendored
  packages under `vendor/golang.org/x/` carry The Go Authors notices for 2009,
  2011 through 2019, and 2022 through 2025.
- `github.com/santhosh-tekuri/jsonschema/v6`: no separate copyright line
  appears in the selected `LICENSE` or Go source headers.

## go.yaml.in/yaml/v4 file-scoped terms

The module `LICENSE` is Apache-2.0. Its `NOTICE` identifies the libyaml-derived
files under the MIT license with the additional copyright starting in 2011.
The complete module `NOTICE` text follows:

```text
The following files were ported to Go from C files of libyaml, and thus are
still covered by their original MIT license, with the additional copyright
starting in 2011 when the project was ported over:

- internal/libyaml/api.go
- internal/libyaml/emitter.go
- internal/libyaml/parser.go
- internal/libyaml/reader.go
- internal/libyaml/scanner.go
- internal/libyaml/writer.go
- internal/libyaml/yaml.go
- internal/libyaml/yamlprivate.go

Copyright 2006-2010 Kirill Simonov
https://opensource.org/license/mit

All the remaining project files are covered by the Apache license:

Copyright 2011-2019 Canonical Ltd
Copyright 2025 The go-yaml Project Contributors
http://www.apache.org/licenses/LICENSE-2.0
```

The libyaml-derived files keep the following MIT license text:

```text
Copyright (c) 2006-2010 Kirill Simonov

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Go runtime and standard library

The supported binaries include the Go runtime, the standard library, and
selected Go-vendored packages from Go 1.27.5. The Go `LICENSE` (BSD-3-Clause)
and Go `PATENTS` govern those components. The bundled `LICENSE` and `PATENTS`
files under `vendor/golang.org/x/` match the Go pair. Binary redistributions
must include the shared Go `LICENSE` and `PATENTS` texts.

Selected Go source files also carry the following special notice terms.

### Sun Microsystems

`math/acosh.go` and other selected `math` files carry this notice:

```text
// ====================================================
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunPro, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================
```

`math/cbrt.go` carries this SunSoft variant:

```text
// ====================================================
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunSoft, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================
```

`math/exp.go` carries this notice:

```text
// ====================================================
// Copyright (C) 2004 by Sun Microsystems, Inc. All rights reserved.
//
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================
```

### Stephen L. Moshier

`math/atan.go` and other selected Cephes-derived files carry this notice:

```text
// Cephes Math Library Release 2.8:  June, 2000
// Copyright 1984, 1987, 1989, 1992, 2000 by Stephen L. Moshier
//
// The readme file at http://netlib.sandia.gov/cephes/ says:
//    Some software in this archive may be from the book _Methods and
// Programs for Mathematical Functions_ (Prentice-Hall or Simon & Schuster
// International, 1989) or from the Cephes Mathematical Library, a
// commercial product. In either event, it is copyrighted by the author.
// What you see here may be used freely but it comes with no support or
// guarantee.
//
//   The two known misprints in the book are repaired here in the
// source listings for the gamma function and the incomplete beta
// integral.
//
//   Stephen L. Moshier
//   moshier@na-net.ornl.gov
```

### fiat-crypto

`crypto/internal/fips140/edwards25519/scalar.go` carries this notice:

```text
// fiat-crypto code comes under the following license.
//
//     Copyright (c) 2015-2020 The fiat-crypto Authors. All rights reserved.
//
//     Redistribution and use in source and binary forms, with or without
//     modification, are permitted provided that the following conditions are
//     met:
//
//         1. Redistributions of source code must retain the above copyright
//         notice, this list of conditions and the following disclaimer.
//
//     THIS SOFTWARE IS PROVIDED BY the fiat-crypto authors "AS IS"
//     AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO,
//     THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR
//     PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL Berkeley Software Design,
//     Inc. BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL,
//     EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO,
//     PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
//     PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
//     LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
//     NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
//     SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

`crypto/internal/fips140/nistec/p256_ordinv.go` carries this alternate
fiat-crypto copyright and AUTHORS reference:

```text
//	 Copyright (c) 2015-2020 the fiat-crypto authors (see the AUTHORS file)
//	 All rights reserved.
```

The conditions and disclaimer for that file are the equivalent BSD-1-Clause
terms in the `scalar.go` notice above.

### Lucent Technologies, Vita Nuova and Go Authors

The selected `darwin/amd64` and `linux/amd64` Go 1.27.5 closures include
`runtime/memmove_amd64.s`, which carries this notice:

```text
// Derived from Inferno's libkern/memmove-386.s (adapted for amd64)
// https://bitbucket.org/inferno-os/inferno-os/src/master/libkern/memmove-386.s
//
//         Copyright © 1994-1999 Lucent Technologies Inc. All rights reserved.
//         Revisions Copyright © 2000-2007 Vita Nuova Holdings Limited (www.vitanuova.com).  All rights reserved.
//         Portions Copyright 2009 The Go Authors. All rights reserved.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
```
