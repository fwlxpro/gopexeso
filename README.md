```  ________  ________          ________  _______      ___    ___ _______   ________  ________     
|\   ____\|\   __  \        |\   __  \|\  ___ \    |\  \  /  /|\  ___ \ |\   ____\|\   __  \    
\ \  \___|\ \  \|\  \       \ \  \|\  \ \   __/|   \ \  \/  / | \   __/|\ \  \___|\ \  \|\  \   
 \ \  \  __\ \  \\\  \       \ \   ____\ \  \_|/__  \ \    / / \ \  \_|/_\ \_____  \ \  \\\  \  
  \ \  \|\  \ \  \\\  \       \ \  \___|\ \  \_|\ \  /     \/   \ \  \_|\ \|____|\  \ \  \\\  \ 
   \ \_______\ \_______\       \ \__\    \ \_______\/  /\   \    \ \_______\____\_\  \ \_______\
    \|_______|\|_______|        \|__|     \|_______/__/ /\ __\    \|_______|\_________\|_______|
                                                   |__|/ \|__|             \|_________|         
```
---
![MIT](https://img.shields.io/badge/MIT-green?style=for-the-badge) ![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white) ![NeoVim](https://img.shields.io/badge/NeoVim-%2357A143.svg?&style=for-the-badge&logo=neovim&logoColor=white) ![Windows](https://img.shields.io/badge/Windows-0078D6?style=for-the-badge&logo=windows&logoColor=white)

[![Typing SVG](https://readme-typing-svg.demolab.com?font=Cascadia+Code&weight=500&size=35&pause=1000&center=true&width=435&lines=O+projektu)](https://git.io/typing-svg)

> GoPexeso je CLI hra napsaná v Go. Hraješ proti počítači — zadáváš pozice karet a program vyhodnocuje tahy. Počítač si pamatuje posledních 5 karet které viděl a podle toho hraje. Karty se načítají z JSON souboru, takže si můžeš vytvořit vlastní sady.
>
> Reference od: ![Claude](https://img.shields.io/badge/Claude-D97757?style=for-the-badge&logo=claude&logoColor=white) (Jop jsem linej psat popis)

[![Typing SVG](https://readme-typing-svg.demolab.com?font=Cascadia+Code&weight=500&size=35&pause=1000&center=true&width=435&lines=Instalace+projektu)](https://git.io/typing-svg)

> Nainstalujte Golang z officiálních stránek [Viz](https://go.dev/dl/)
>
> **Naklonujte projekt do vaší zvolené directory**
>
> Následně zadejte do terminálu ->
> ```
> git clone https://github.com/fwlxpro/gopexeso
> cd gopexeso
> go build
> ```
> Musíte se samozřejmě nacházet ve složce gopexeso.
>
> Následně se vám objeví program typu: gopexeso.exe který můžete otevřít **gratulace hrajete!**

[![Typing SVG](https://readme-typing-svg.demolab.com?font=Cascadia+Code&weight=500&size=35&pause=1000&center=true&width=435&lines=Hern%C3%AD+mechaniky)](https://git.io/typing-svg)

> Hráč a počítač se střídají v tazích. Na každý tah se otočí dvě karty — zadáváš řádek a sloupec. Pokud se karty shodují, získáváš bod a hraješ znovu. Pokud ne, přichází soupeř na řadu.
>
> Počítač si pamatuje posledních 5 karet které viděl — ať už při svém tahu nebo při tvém. Starší karty mu postupně vypadávají z paměti, stejně jako u člověka.
>
> Hra končí když jsou všechny páry nalezeny. Vyhrává ten s více body.
>
> Reference od: ![Claude](https://img.shields.io/badge/Claude-D97757?style=for-the-badge&logo=claude&logoColor=white)

> [!IMPORTANT]
> Ve složce json-example se nachází příklad jakou mají datasety s kartama strukturu. Pokud chcete mít lepší a delší herní zážitek doporučujeme vytvořit vlastní dataset.

> [!NOTE]
> Hře chybí ještě spoustu herních mechanik hlavně ze strany počítače. Pokud se rozhodnete projekt kontributovat, máte v projektu rozdělaný koncept paměti — počítač si pamatuje poslední 5 karet kterou buď hráč nebo on sám otočil. Do budoucna by jsem taky uvítal přidání algoritmu který by vypočítával pravděpodobnost rozmístění karet. Pokud nevíte jak se vypočítává pravděpodobnost [viz zde](https://www.wikihow.cz/Jak-vypo%C4%8D%C3%ADtat-pravd%C4%9Bpodobnost).

> [!TIP]
> Na projektu se aktivně pracuje a slouží tak též jako edukační materiál pro nováčky v Go. V kódu naleznete komentáře popisující různé vztahy mezi funkcemi a jejich význam.

---
Made by Fwlxpro with ❤️
