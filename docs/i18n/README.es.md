# Misty Camp

**Convierte un álbum o una pista de BandCamp en archivos MP3 bien organizados.**

Misty Camp es un descargador de BandCamp local-first. Pega la URL de una página de álbum o pista y analizará la lista de pistas, descargará los MP3 en paralelo y escribirá el título, el artista, el álbum, el número de pista y la portada como etiquetas ID3. La aplicación está hecha con Wails v3 y Vue 3, y ofrece temas claro / oscuro y nueve idiomas de interfaz.

[English](../../README.md) · [简体中文](README.zh-Hans.md) · [繁體中文](README.zh-Hant.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · **Español** · [Italiano](README.it.md) · [한국어](README.ko.md)

> **Aviso para usuarios de China continental:** BandCamp normalmente no es accesible directamente desde China continental y **es obligatorio usar un proxy** para descargar con Misty Camp. Ve a Ajustes → Proxy, activa el proxy, introduce una dirección HTTP / HTTPS / SOCKS5 que funcione, guarda los ajustes y comienza la descarga.

![Página de descarga de Misty Camp](../screenshots/home.png)

![Página de ajustes de Misty Camp](../screenshots/setting.png)

## Funciones

- **Álbumes y pistas**: admite enlaces de páginas de álbum y pista de BandCamp.
- **Etiquetado automático**: escribe ID3v2 con título, artista, álbum, número de pista y portada.
- **Descargas en paralelo**: descarga 1–10 pistas a la vez según la configuración; la portada se reutiliza dentro de una tarea.
- **Escritura segura**: primero se escribe en un archivo temporal `.part` y, tras el etiquetado, se renombra de forma atómica; una interrupción o un error nunca deja un archivo que parezca completo.
- **Reintentos automáticos**: tiempos de espera unificados para páginas, portadas y audio; los errores de red, 429 y 5xx se reintentan automáticamente.
- **Sin descargas duplicadas**: si ya existe un archivo no vacío con el mismo nombre, se omite y se indica en el registro de descargas.
- **Compatibilidad con proxy**: proxies HTTP / HTTPS / SOCKS5.
- **Varios estilos de interfaz**: claro / oscuro / seguir al sistema y nueve idiomas: English, 简体中文, 繁體中文, 日本語, Français, Deutsch, Español, Italiano, 한국어.
- **Memoria de ventana**: restaura el tamaño, la posición y el estado maximizado / pantalla completa en el siguiente inicio.
- **Actualizaciones automáticas**: comprueba GitHub Releases al iniciar y desde Ajustes, verifica la descarga con SHA-256 y reinicia en la nueva versión.

## Descarga e instalación

Ve a [GitHub Releases](https://github.com/caiknife/misty-camp/releases) y descarga el archivo correspondiente a tu plataforma:

| Sistema | Elige el archivo que contenga esta etiqueta |
| --- | --- |
| macOS (chip de Apple) | `mac_arm64` (`.tar.gz`) |
| macOS (Intel) | `mac_intel` (`.tar.gz`) |
| Windows (x64) | `windows_x64` (`.zip`) |
| Windows (ARM64) | `windows_arm64` (`.zip`) |
| Linux (x64) | `linux_x64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |
| Linux (ARM64) | `linux_arm64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |

- **macOS**: descomprime el `.tar.gz`, mueve `misty-camp.app` a Aplicaciones y ábrela. Si macOS bloquea la aplicación, haz clic derecho sobre ella en Finder y elige «Abrir», o permítela en «Ajustes del Sistema → Privacidad y seguridad».
- **Windows**: descomprime el `.zip` y ejecuta `misty-camp.exe`. Si aparece SmartScreen, confirma que el archivo proviene de las Releases de este proyecto y elige «Más información → Ejecutar de todas formas».
- **Linux**: descarga el `.AppImage`, hazlo ejecutable antes de abrirlo, o instala el paquete `.deb`, `.rpm` o `.pkg.tar.zst` de tu distribución. Los paquetes `.deb` / `.rpm` / Arch necesitan GTK4 y WebKitGTK 6.0 (por ejemplo Ubuntu 24.04 o posterior).
- **Otras plataformas**: puedes compilar desde el código fuente; consulta la [guía de desarrollo](../development.md) (actualmente en chino).

> Las Releases oficiales ofrecen por ahora paquetes para Linux, macOS y Windows. El nombre exacto de los archivos puede variar; consulta la página de Releases.

## Inicio rápido

1. Abre Misty Camp y ve a la página Descargar en la barra lateral izquierda.
2. Copia la URL de la página del **álbum o la pista** de BandCamp y pégala en el campo Enlace de BandCamp.
3. Comprueba la ubicación en la tarjeta Ruta de descarga actual. Pulsa Abrir carpeta de descargas para ver la carpeta o Cambiar carpeta para elegir otra ubicación en Ajustes.
4. Pulsa Iniciar descarga. El registro de descargas mostrará el progreso: Analizando, Iniciando descarga, Escribiendo etiquetas, etc.
5. Al terminar, verás abajo **Descarga completada** con una **cuenta atrás de 10 segundos**. Pulsa Abrir carpeta de descargas en el aviso para ver los archivos; el aviso se cerrará solo cuando termine la cuenta atrás.

Mientras se descarga, el botón cambia a Descargando… y se desactiva. Solo se puede ejecutar una tarea de descarga a la vez; espera a que termine antes de iniciar otra.

## Enlaces compatibles

```text
https://<artist>.bandcamp.com/album/<album-slug>
https://<artist>.bandcamp.com/track/<track-slug>
```

- El enlace debe ser una **página de álbum o pista** en un dominio `https://*.bandcamp.com`. Puede terminar en `/` y puede contener parámetros de consulta.
- Se admiten subdominios de artistas y slugs con guiones.
- No se admiten páginas de inicio, búsqueda o listas de reproducción de BandCamp, otros sitios ni URL directas a archivos de audio.
- Si el formato del enlace no es válido, verás «Introduce un enlace de descarga» o «Introduce un enlace de BandCamp válido».

## Archivos descargados y etiquetas

La carpeta de descargas predeterminada es `MistyDownload` dentro de tu carpeta personal. Cada álbum tiene su propia carpeta y cada pista se convierte en un archivo MP3:

```text
<carpeta de descargas>/<artista>/<álbum>/01 - <artista> - <título>.mp3
<carpeta de descargas>/<artista>/<álbum>/02 - <artista> - <título>.mp3
```

Cada MP3 se etiqueta con:

- Título (Title)
- Artista (Artist)
- Álbum (Album)
- Número de pista (Track)
- Portada (Front Cover)

El audio es la versión MP3 que ofrece la página de BandCamp (128 kbps).

Algunos detalles:

- **El archivo ya existe**: si ya hay un archivo no vacío con el mismo nombre en la ubicación de destino, se omite; no se sobrescribe ni se vuelven a escribir sus etiquetas. Si quieres descargarlo de nuevo, borra primero el archivo antiguo.
- **Limpieza de nombres**: los caracteres no seguros para el sistema de archivos se sustituyen por comas y los campos vacíos reciben nombres provisionales. Las rutas generadas siempre permanecen dentro de la carpeta de descargas.
- **Archivos temporales**: durante la descarga aparecen archivos `.misty-download-*.part`. Si todo va bien se renombran a `.mp3`; si falla, se eliminan automáticamente.
- **Fallos y reintentos**: los errores de red temporales y las respuestas 429 / 5xx se reintentan dos veces. Que una pista falle no detiene las demás; al terminar se muestra el número de fallos y puedes consultar los detalles en el Registro de descargas.
- **Registro de descargas**: solo se guarda en memoria durante la ejecución actual y se borra al cerrar la aplicación.

## Ajustes

Abre Ajustes desde la barra lateral izquierda. Después de cambiar los ajustes pulsa Guardar ajustes; la página confirmará «Ajustes guardados».

### Ruta de descarga

- Pulsa Elegir carpeta para seleccionar un directorio y después Guardar ajustes.
- La ruta predeterminada es `MistyDownload` dentro de tu carpeta personal. Si no existe, se crea en la primera descarga o al pulsar Abrir carpeta de descargas.
- La tarjeta Ruta de descarga actual de la página Descargar tiene Abrir carpeta de descargas para abrir el gestor de archivos del sistema, y el enlace Cambiar carpeta, que lleva a Ajustes.

### Descargas simultáneas

- Rango: 1–10; valor predeterminado: 10.
- Un valor mayor descarga más pistas a la vez y consume más ancho de banda.

### Proxy

- Activa el interruptor del proxy e introduce una dirección como `http://127.0.0.1:7890` o `socks5://127.0.0.1:7897`.
- Se admiten HTTP / HTTPS / SOCKS5; el formato es `protocolo://host:puerto`.
- El proxy se usa para analizar páginas, descargar portadas y descargar audio. Guarda los ajustes para que se aplique a la próxima tarea.
- Desactivar el proxy no borra la dirección escrita, para que puedas volver a activarlo más tarde.

### Restaurar valores

Restaurar valores restablece y guarda de inmediato: la carpeta de descargas vuelve a la predeterminada, las descargas simultáneas vuelven a 10, el proxy se desactiva y se borra su dirección.

### Actualizaciones de software

La sección Actualizaciones de software de Ajustes muestra la versión actual y un botón Buscar actualizaciones. Misty Camp también comprueba automáticamente al iniciar. Si encuentra una versión nueva, la ventana muestra sus notas. Elige Descargar e instalar y, al terminar, Reiniciar para actualizar; el paquete descargado se verifica con su suma SHA-256 antes de instalarlo.

En Linux, la actualización integrada solo está disponible para la versión AppImage. Si instalaste el paquete `.deb`, `.rpm` o Arch, actualízalo con tu gestor de paquetes.

## Apariencia e idioma

- El **botón del globo** de la barra de título cambia el idioma de la interfaz: seguir al sistema, 简体中文, 繁體中文, English, 日本語, Français, Deutsch, Español, Italiano y 한국어. Un aviso muestra el idioma recién seleccionado.
- El **botón de apariencia** de la barra de título alterna seguir al sistema → claro → oscuro. Las preferencias de tema e idioma se guardan en el equipo y se restauran en el siguiente inicio.
- El tamaño, la posición y el estado maximizado / pantalla completa de la ventana se recuerdan automáticamente; si cambian las pantallas, la ventana vuelve a una zona visible.

## Preguntas frecuentes

**«Introduce un enlace de descarga» o «Introduce un enlace de BandCamp válido»**
Pega una URL completa `https://` de una página de álbum o pista; debe contener `bandcamp.com/album/...` o `bandcamp.com/track/...`.

**«No se pudo cargar la página. Inténtalo de nuevo.» o «No se pudo analizar la página. Inténtalo de nuevo.»**
Comprueba la conexión de red y los ajustes del proxy, asegúrate de que el enlace se abre en el navegador y vuelve a intentarlo. Los cambios en la estructura de las páginas de BandCamp también pueden hacer fallar el análisis.

**«No se encontraron pistas descargables»**
La página no tiene audio descargable o no es una página de álbum / pista compatible. Comprueba que hayas pegado una URL completa de una página de BandCamp.

**En el registro aparece «El archivo ya existe»**
Ya hay un archivo no vacío con el mismo nombre en la carpeta de destino y Misty Camp lo omite. Si quieres descargarlo de nuevo, borra ese archivo.

**«Ya hay una descarga en curso»**
Otra tarea de descarga aún no ha terminado. Espera a que finalice antes de iniciar otra.

**Algunos o todos los archivos no se pudieron descargar**
Consulta los motivos en el Registro de descargas, comprueba red, proxy y permisos de disco y vuelve a intentarlo. Los archivos ya descargados no se descargan otra vez; las pistas fallidas se reintentan en la siguiente tarea.

**No encuentro los archivos descargados**
Pulsa Abrir carpeta de descargas en la tarjeta Ruta de descarga actual o busca la ruta que muestra la aplicación. De forma predeterminada es `MistyDownload` dentro de tu carpeta personal.

**¿Misty Camp sube mis datos?**
No requiere cuenta y no incluye telemetría. El contenido descargado solo se escribe en la carpeta local que elijas y la configuración permanece en tu equipo.

## Archivos de configuración

- **Preferencias**: `~/.misty/pref.json` (carpeta de descargas, descargas simultáneas, ajustes del proxy).
- **Estado de la ventana**: `misty-camp/window_state.json` dentro del directorio de configuración del sistema. En macOS: `~/Library/Application Support/misty-camp/window_state.json`. La variable de entorno `MISTY_CONFIG_DIR` permite cambiar su ubicación temporalmente.
- **Registro de descargas**: solo se conserva en memoria durante la ejecución actual y se borra al salir.

## Más documentación

- [Guía de desarrollo](../development.md) (actualmente en chino): tecnologías, arquitectura, compilación y pruebas.
- [Índice de la documentación](../README.md).
- [Marca e iconos](../brand/README.md): directrices de marca y recursos de iconos de Misty Camp.
