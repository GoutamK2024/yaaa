# Third-Party Notices

This project includes the following third-party dependencies. Licenses are grouped by type with full texts and copyright attributions.

## Dependency Summary (shipped build dependencies)

| Module | Version | License | Copyright |
|--------|---------|---------|-----------|
| charm.land/bubbles/v2 | v2.2.2 | MIT | Copyright (c) 2020-2026 Charmbracelet, Inc. |
| charm.land/bubbletea/v2 | v2.3.0 | MIT | Copyright (c) 2020-2026 Charmbracelet, Inc. |
| charm.land/lipgloss/v2 | v2.0.6 | MIT | Copyright (c) 2021-2026 Charmbracelet, Inc. |
| github.com/bits-and-blooms/bitset | v1.24.6 | BSD-3-Clause | Copyright (c) 2014 the bitset authors. All rights reserved. |
| github.com/charmbracelet/colorprofile | v0.4.3 | MIT | Copyright (c) 2020-2024 Charmbracelet, Inc. |
| github.com/charmbracelet/ultraviolet | v0.0.0-20261204153200-39a299002c94 | MIT | Copyright (c) 2025 Charmbracelet, Inc. |
| github.com/charmbracelet/x/ansi | v0.12.0 | MIT | Copyright (c) 2023 Charmbracelet, Inc. |
| github.com/charmbracelet/x/term | v0.2.2 | MIT | Copyright (c) 2023 Charmbracelet, Inc. |
| github.com/charmbracelet/x/termios | v0.1.1 | MIT | Copyright (c) 2023 Charmbracelet, Inc. |
| github.com/charmbracelet/x/windows | v0.2.2 | MIT | Copyright (c) 2023 Charmbracelet, Inc. |
| github.com/clipperhouse/displaywidth | v0.11.0 | MIT | Copyright (c) 2025 Matt Sherman |
| github.com/clipperhouse/uax29/v2/graphemes | v2.7.0 | MIT | Copyright (c) 2020 Matt Sherman |
| github.com/lucasb-eyer/go-colorful | v1.4.1 | MIT | Copyright (c) 2013 Lucas Beyer |
| github.com/mattn/go-runewidth | v0.0.31 | MIT | Copyright (c) 2016 Yasuhiro Matsumoto |
| github.com/muesli/cancelreader | v0.2.2 | MIT | Copyright (c) 2022 Erik Geiser and Christian Muehlhaeuser |
| github.com/rivo/uniseg | v0.4.8-0.20261110175422-3a370411ca06 | MIT | Copyright (c) 2019 Oliver Kuederle |
| github.com/xo/terminfo | v1.0.0 | MIT | Copyright (c) 2016 Anmol Sethi |
| golang.org/x/sync/errgroup | v0.22.0 | BSD-3-Clause | Copyright 2009 The Go Authors. |
| golang.org/x/sys/unix | v0.51.0 | BSD-3-Clause | Copyright 2009 The Go Authors. |

---

## Full License Texts

### MIT License

The following dependencies use the MIT License. The standard MIT text is reproduced below; each dependency's specific copyright line is listed in the table above.

```
MIT License

Copyright (c) <year> <copyright holders>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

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

### BSD 3-Clause License

The following dependencies use the BSD 3-Clause License:
- github.com/bits-and-blooms/bitset
- golang.org/x/sync/errgroup
- golang.org/x/sys/unix

```
Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its
   contributors may be used to endorse or promote products derived from
   this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

Copyright holders:
- Copyright (c) 2014 the bitset authors. All rights reserved.
- Copyright 2009 The Go Authors.

---

## Note on Test-Only Dependencies

The following dependencies are used only in tests and are **not** shipped in the final binary:
- `github.com/stretchr/testify` v1.12.1 — MIT License
- `go.yaml.in/yaml/v3` v3.0.5 — Dual MIT / Apache-2.0 License

They are documented here for completeness but their licenses are not included in the shipped artifact.

---

## Note on Other Dependencies in Module Graph

The following modules appear in `go list -m all` but are **pruned** (not required for the build) and have no `go.sum` entry:
- `github.com/MakeNowJust/heredoc`
- `github.com/atotto/clipboard`
- `github.com/charmbracelet/harmonica`
- `github.com/clipperhouse/stringish`
- `github.com/dustin/go-humanize`
- `github.com/sahilm/fuzzy`
- `github.com/stretchr/objx`
- `github.com/aymanbagabas/go-udiff` (MIT/BSD)
- `charm.land/cvt` (Apache-2.0, has NOTICE)

Since they are not compiled into the binary, their licenses do not apply to the distributed artifact. They are listed for transparency.

---

*Generated with `go-licenses` on $(date -u +"%Y-%m-%d")*