# Random walk

## Dependencies

Install golang (v1.13 and above) and SDL2

On **Ubuntu 22.04 and above**, type:
```bash
    apt install golang
    apt install libsdl2{,-image,-mixer,-ttf,-gfx}-dev
```

On **Fedora 36 and above**, type:
```bash
    dnf install golang
    dnf install SDL2{,_image,_mixer,_ttf,_gfx}-devel
```

On **Arch Linux**, type:
```bash
    pacman -S go
    pacman -S sdl2{,_image,_mixer,_ttf,_gfx}
```

On **Gentoo**, type:
```bash
    emerge dev-lang/go
    emerge -av libsdl2 sdl2-{image,mixer,ttf,gfx}
```

On **macOS**, install SDL2 via Homebrew like so:
```bash
    brew install go
    brew install sdl2{,_image,_mixer,_ttf,_gfx} pkg-config
```

**Compile**

```bash
    go build -o ./random-walk -ldflags="-s -w"
```

Usage

```bash
    ./random-walk

```

**Usage with options**

```bash
    ./random-walk -w 900 -h 900 -n 6 -c -ll 5 -lo 5 -rr 5 -s 1 -lm

```

```bash
Usage of ./random-walk:
  -c    Position every line start at center
  -h int
        Window height (default 300)
  -ll int
        Lenght of line (default 1)
  -lm
        Enable light mode
  -lo int
        Set random number to add to basic length of line (default 1)
  -n int
        Number of line (default 1)
  -rr int
        Set refresh rate in milliseconds (default 1)
  -s int
        Size of a pixel line (default 1)
  -w int
        Window width (default 900)

```
