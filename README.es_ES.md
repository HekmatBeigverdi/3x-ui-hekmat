[English](/README.md) | [فارسی](/README.fa_IR.md) | [العربية](/README.ar_EG.md) |  [中文](/README.zh_CN.md) | [Español](/README.es_ES.md) | [Русский](/README.ru_RU.md)

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./media/3x-ui-dark.png">
    <img alt="3x-ui" src="./media/3x-ui-light.png">
  </picture>
</p>

[![Release](https://img.shields.io/github/v/release/HekmatBeigverdi/3x-ui-hekmat.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/HekmatBeigverdi/3x-ui-hekmat/release.yml.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/actions)
[![GO Version](https://img.shields.io/github/go-mod/go-version/HekmatBeigverdi/3x-ui-hekmat.svg)](#)
[![Downloads](https://img.shields.io/github/downloads/HekmatBeigverdi/3x-ui-hekmat/total.svg)](https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases/latest)
[![License](https://img.shields.io/badge/license-GPL%20V3-blue.svg?longCache=true)](https://www.gnu.org/licenses/gpl-3.0.en.html)

**3X-UI** — panel de control avanzado basado en web de código abierto diseñado para gestionar el servidor Xray-core. Ofrece una interfaz fácil de usar para configurar y monitorear varios protocolos VPN y proxy.

> [!IMPORTANT]
> Este proyecto es solo para uso personal y comunicación, por favor no lo use para fines ilegales, por favor no lo use en un entorno de producción.

Como una versión mejorada del proyecto X-UI original, 3X-UI proporciona mayor estabilidad, soporte más amplio de protocolos y características adicionales.

## Fuentes DAT personalizadas GeoSite / GeoIP

Los administradores pueden añadir archivos `.dat` de GeoSite y GeoIP desde URLs en el panel (mismo flujo que los geoficheros integrados). Los archivos se guardan junto al binario de Xray (`XUI_BIN_FOLDER`, por defecto `bin/`) con nombres fijos: `geosite_&lt;alias&gt;.dat` y `geoip_&lt;alias&gt;.dat`.

**Enrutamiento:** use la forma `ext:`, por ejemplo `ext:geosite_myalias.dat:tag` o `ext:geoip_myalias.dat:tag`, donde `tag` es un nombre de lista dentro del DAT (igual que en archivos regionales como `ext:geoip_IR.dat:ir`).

**Alias reservados:** solo para comprobar si un nombre está reservado se compara una forma normalizada (`strings.ToLower`, `-` → `_`). Los alias introducidos y los nombres en la base de datos no se reescriben; deben cumplir `^[a-z0-9_-]+$`. Por ejemplo, `geoip-ir` y `geoip_ir` chocan con la misma entrada reservada.

## Inicio Rápido

```
curl -fsSL https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases/latest/download/install.sh -o /tmp/x-ui-hekmat-install.sh
sudo bash /tmp/x-ui-hekmat-install.sh
```

Para documentación completa, visita la [Wiki del proyecto](https://github.com/HekmatBeigverdi/3x-ui-hekmat#readme).

## Un Agradecimiento Especial a

- [alireza0](https://github.com/alireza0/)

## Reconocimientos

- [Iran v2ray rules](https://github.com/chocolate4u/Iran-v2ray-rules) (Licencia: **GPL-3.0**): _Reglas de enrutamiento mejoradas para v2ray/xray y v2ray/xray-clients con dominios iraníes incorporados y un enfoque en seguridad y bloqueo de anuncios._
- [Russia v2ray rules](https://github.com/runetfreedom/russia-v2ray-rules-dat) (Licencia: **GPL-3.0**): _Este repositorio contiene reglas de enrutamiento V2Ray actualizadas automáticamente basadas en datos de dominios y direcciones bloqueadas en Rusia._

Independent Hekmat distribution based on 3X-UI v2.9.1 (original project: MHSanaei/3x-ui, attribution only). GPL-3.0 remains in effect. See [deployment and release instructions](DEPLOYMENT.md).
