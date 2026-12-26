# Instalación, actualizaciones y recuperación de Gio

**Versión estable vigente:** [Música Nativa 1.3.0](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0). Gio está diseñado para Windows 10/11 x64; no requiere WebView2 ni privilegios de administrador para su instalación por usuario.

## Elegir el archivo correcto

| Activo | Uso |
| --- | --- |
| [Musica-Nativa-Gio-Setup-v1.3.0.exe](https://github.com/sergioc0702/musica-nativa/releases/download/v1.3.0/Musica-Nativa-Gio-Setup-v1.3.0.exe) | Instalador nativo para primera instalación o reinstalación. |
| `musica-nativa-gio-windows-amd64.exe` | Ejecutable nativo portable y activo que utiliza el actualizador de Gio. |
| `SHA256SUMS-GIO` | Manifiesto de integridad de los dos binarios anteriores. |
| `Musica-Nativa-Setup-v1.3.0.exe`, `musica-nativa-windows-amd64.exe`, `SHA256SUMS` | Activos de la [edición Wails](../legacy-wails.md), independiente de Gio. |

Descarga únicamente desde el repositorio oficial. El SHA-256 del manifiesto permite comprobar que los archivos descargados coinciden con los publicados; **no equivale a Authenticode, ni a una firma criptográfica independiente del repositorio**. Los ejecutables no están firmados. Si Windows advierte sobre un editor no identificado, verifica el archivo antes de decidir ejecutarlo.

Si descargaste los dos binarios Gio y su manifiesto en la misma carpeta, puedes verificarlos en PowerShell sin ejecutarlos:

```powershell
Get-Content .\SHA256SUMS-GIO
Get-FileHash .\Musica-Nativa-Gio-Setup-v1.3.0.exe -Algorithm SHA256
Get-FileHash .\musica-nativa-gio-windows-amd64.exe -Algorithm SHA256
```

Compara cada hash con la línea correspondiente del manifiesto. Si alguno no coincide, no ejecutes ese archivo. Las sumas verificadas de 1.2.0 están en la [verificación oficial](../releases/verification-1.2.0.md).

## Instalar

1. Ejecuta el instalador Gio verificado.
2. Una vez finalizada la instalación, abre **Música Nativa Gio** desde Inicio.
3. Selecciona **Añadir música** para registrar tus carpetas musicales.

La instalación coloca `musica-nativa-gio.exe`, el marcador de instalación y el desinstalador en `%LOCALAPPDATA%\Programs\Musica Nativa Gio`. Los accesos directos y el registro de desinstalación pertenecen a Gio; no reemplazan a Wails.

La copia portable puede utilizar las funciones de biblioteca y reproducción, pero no permite instalar actualizaciones sobre sí misma. Para tener el canal de actualización integrado, utiliza el instalador oficial.

## Actualizar mediante la aplicación

**En la interfaz anterior a 1.2.0:** abre Ajustes, baja hasta el control **Buscar actualizaciones Gio** (puede mostrar el resultado de una consulta anterior) y púlsalo. Si aparece **Gio v1.3.0 disponible**, elige **Descargar, instalar y reiniciar Gio**.

**Desde 1.2.0:** después del primer frame saludable de cada arranque, la edición instalada consulta silenciosamente el canal estable. Una nueva versión compatible aparece como un aviso en la barra lateral; en ventanas pequeñas se muestra un indicador junto a Ajustes. También puedes consultar manualmente desde **Ajustes → Actualizaciones → Buscar actualizaciones**.

| Estado de mantenimiento | Significado |
| --- | --- |
| Sin comprobar / Buscando | No hay una consulta terminada o está en curso. |
| Al día | La última consulta no encontró una versión estable Gio superior. |
| Actualización disponible | La interfaz muestra la versión candidata y su tamaño. |
| Descargando y verificando | Se está preparando el ejecutable de la versión confirmada. |
| Reiniciando | El helper sustituye y arranca la aplicación. |
| No se pudo completar | Consulta el mensaje y conserva la versión instalada hasta resolver el problema. |

Desde 1.2.0, selecciona instalar y confirma la versión exacta junto con el reinicio. La consulta automática **no descarga ni ejecuta un programa nuevo por su cuenta**, no interrumpe la reproducción y no usa un temporizador de sondeo continuo. La autorización de instalar sí implica cerrar y reiniciar la app; conviene hacerlo cuando no se escucha música. Las compilaciones portables y de pruebas con probe no consultan automáticamente.

## Cómo se protege la actualización

El actualizador nativo solo acepta releases estables de `sergioc0702/musica-nativa`, mayores a la versión actual, con los activos exactos `musica-nativa-gio-windows-amd64.exe` y `SHA256SUMS-GIO`. Ignora borradores, prereleases y releases sin esos archivos separados. Se exige HTTPS y un host de activos permitido, tamaño acotado, coincidencia de SHA-256, PE Windows amd64 y ruta oficial de instalación con marcador válido.

1. Descarga y verifica el candidato en un directorio único `.native-update-*` dentro de la instalación.
2. Un helper espera que el proceso anterior cierre y adquiere el lock exclusivo del perfil Gio.
3. Crea una instantánea SQLite consistente mediante `VACUUM INTO` y conserva el ejecutable anterior.
4. Sustituye el ejecutable por el candidato y lo inicia. El nuevo proceso confirma su primer frame saludable después de recibir AppState.
5. Desde 1.3.0, al confirmar el arranque, se sincroniza la versión del registro de desinstalación de la instalación identificada y se notifica a Windows del icono actualizado, sin reiniciar Explorer ni borrar la caché global.
6. Si el arranque no se confirma antes de 35 segundos o el proceso sale, intenta restaurar el binario anterior y reiniciarlo; conserva el respaldo para revisión.

Cada transacción tiene un lock de instalación propio. Si otro proceso usa el perfil o Windows impide reemplazar archivos, no se fuerza el cierre de procesos ajenos ni se elimina la biblioteca. Un fallo inesperado puede dejar un lock residual; no borres el lock ni los archivos de respaldo sin comprobar antes si hay una actualización activa.

## Biblioteca, copias y migración

La base SQLite de Gio está en `%APPDATA%\MusicaNativaGio\library.db`. Contiene el catálogo, preferencias, themes, letras, listas, historial y metadatos/carátulas; no contiene tus archivos de música completos. El audio se reproduce desde las carpetas registradas. Desinstalar Gio conserva la carpeta del perfil.

Para respaldar tu biblioteca, cierra la aplicación y copia la carpeta completa `%APPDATA%\MusicaNativaGio` a una ubicación segura. Copia también las carpetas musicales si deseas conservar los archivos de audio. Al restaurar, cierra primero las aplicaciones que usen el perfil y no sobrescribas un perfil existente sin respaldarlo.

La edición Wails utiliza `%APPDATA%\MusicaNativa\library.db`, un perfil separado. Si todavía no existe una biblioteca Gio, puedes importar explícitamente una instantánea:

```powershell
& "$env:LOCALAPPDATA\Programs\Musica Nativa Gio\musica-nativa-gio.exe" --import-stable
```

Hazlo con Gio cerrado. También puedes invocar `--import-stable` con un binario Gio compilado localmente. La importación no sobrescribe un destino que ya exista, ni modifica la biblioteca Wails. Si ya usas Gio, no borres su base para volver a importar.

### Recuperación después de un fallo

En cada directorio `.native-update-*` pueden permanecer `previous.exe` y `library-before-update.db`. El helper puede restaurar automáticamente **el ejecutable**, pero no restaura automáticamente la base de datos; un cambio de esquema futuro podría impedir una regresión segura sin intervención.

- Si el nuevo ejecutable no inicia, espera a que termine el helper. No elimines los directorios de recuperación.
- Si sigue fallando, conserva una copia de tu perfil actual, de los dos binarios y del snapshot de actualización antes de intentar recuperación manual.
- No sustituyas un archivo SQLite mientras Gio está activo; comprueba la integridad de los respaldos y su compatibilidad antes de restaurarlos.

## Pruebas y estado verificado

El lanzamiento 1.2.0 aprobó el workflow de Windows, la verificación de artefactos y la prueba aislada de instalación/reinstalación/desinstalación. En una instalación real existente se comprobó la actualización desde un candidato anterior 1.0.6 a 1.1.0 y posteriormente a la release 1.2.0: el binario instalado coincide con el SHA publicado, el perfil conservó sus conteos de canciones, letras e historial, SQLite pasó la comprobación de integridad y la aplicación reinició correctamente. Al abrir Ajustes → Actualizaciones sin pulsar Buscar, 1.2.0 ya mostraba Al día y la hora de comprobación.

La selección de activos, validación y rollback también tienen pruebas automatizadas con transporte HTTP simulado y archivos temporales. La prueba de instalación inicial en Windows limpio sigue siendo distinta de la actualización real y no se considera certificada por estos resultados. Consulta [la evidencia de 1.2.0](../releases/verification-1.2.0.md) y [los comandos para desarrollar y empaquetar](../development.md).
