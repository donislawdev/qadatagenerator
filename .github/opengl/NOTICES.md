# The software renderer in this folder

Mesa 3D, version `26.3.1`. MIT AND Apache-2.0 WITH LLVM-exception AND NCSA AND BSL-1.0 AND BSD-3-Clause AND Zlib.

OpenGL drawn by the processor instead of a graphics card, for the window of QA
Data Generator on Windows. It is not part of `qadg-gui.exe`. It is two files in
a folder called `opengl` beside it:

- `opengl/libgallium_wgl.dll`, 61728256 bytes, SHA-256 `8f6a0670aaf73604ea0ad8241af583a4ebc21d8a0c112102fafe2bf7695ef6c4`
- `opengl/opengl32.dll`, 139264 bytes, SHA-256 `2ae2472a335b400bbc0d16b99981feacb3a7653eb4add6f694ac0e6d6351bbb3`

The window loads them only when the graphics driver gives it no OpenGL, as in
a virtual machine without 3D acceleration, over a remote desktop or on a
server, or when it is started with `-software-gl`. It then starts a second
time and draws everything with the processor, which is slower. On a computer
whose driver draws the window the two files are never opened, and deleting
this folder changes nothing there.

## Where they come from

They are `x64/libgallium_wgl.dll` and `x64/opengl32.dll` out of
`mesa3d-26.3.1-release-msvc.7z`, SHA-256 `64e84cf13d67dd354640bf443ed0445e6a83afd06a5729f0750b3744d633b3f1`, which
pal1000/mesa-dist-win builds from the source of Mesa and publishes at
<https://github.com/pal1000/mesa-dist-win/releases/tag/26.3.1>. The sizes and
sums above are those of the files as that archive holds them. A release of QA
Data Generator signs both files. Signing adds the signature to the end of a
file and records it in two fields of the file's header, so a signed file is
longer and has another SHA-256. The script that signs a release checks that
each signed file, without the signature and with those two fields as they
were, is the file of that archive to the byte, and stops otherwise.

In the repository of QA Data Generator this folder is `.github/opengl`, with
the notices and without the two files. `.github/scripts/fetch_software_renderer.sh`
downloads the archive, refuses it unless its sum is the one above, takes the
two files out, checks each one, and puts them here together with these notices.

## Licences

The archive carries no licence file. What is compiled into the two files was
read from the files themselves, which name Mesa 26.3.1 and LLVM 23.1.6, and the
texts in this folder are taken from the source of those two versions and of
the Direct3D 12 headers and zlib at the versions the build information of that
release names, 1.620.2 and 1.3.2, in `buildinfo/msvc.txt` at the tag. The first
file holds the part of zlib that writes a compressed file, whose messages it
carries. That build information also names zstd, which is not compiled into
the files: the only mention of it is a message of LLVM saying it was built
without it. The second file imports the first, and beyond that they import
libraries of Windows itself and no other.

| File in this folder | What it holds | Licence |
|---|---|---|
| `LICENSE-Mesa.txt` | the notices of the core library, of each driver compiled in, and of the shader texts kept in the file | MIT, BSD-3-Clause |
| `LICENSE-BSL-1.0.txt` | the licence of the C11 threads library, which Mesa compiles on Windows in place of `<threads.h>`, as Mesa keeps it in `licenses/BSL-1.0` | BSL-1.0 |
| `LICENSE-LLVM.txt` | `llvm/LICENSE.TXT` at the tag `llvmorg-23.1.6`, whole. LLVM is what turns shaders into machine code. The text ends with LLVM's older licence, which LLVM says still covers a small part of its code alone | Apache-2.0 WITH LLVM-exception, NCSA |
| `LICENSE-DirectX-Headers.txt` | `LICENSE` of the Direct3D 12 headers at the tag `v1.620.2`, whole | MIT |
| `LICENSE-zlib.txt` | `LICENSE` of zlib at the tag `v1.3.2`, whole. zlib is a library that compresses data | Zlib |
