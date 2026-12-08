# Third-party notices / Fremdkomponenten

MIT applies to the project's own code and documentation to the extent the project owner holds the necessary rights. It does not relicense third-party software, trademarks or vendor materials.

- Go runtime and standard library: BSD-style license; copies of Go's LICENSE and PATENTS are in `licenses/`.
- ESP-IDF: Apache-2.0 and component-specific terms; see https://github.com/espressif/esp-idf and the installed SDK notices.
- Espressif USB components: exact dependency specifications in `ESP32-S3/main/idf_component.yml`; consult each downloaded component's LICENSE before distributing compiled firmware. https://components.espressif.com/components/espressif/usb_host_ch34x_vcp ; https://components.espressif.com/components/espressif/usb_host_cdc_acm ; https://components.espressif.com/components/espressif/led_strip
- Legacy Linux bridge: Python standard library and optional pyserial (BSD-3-Clause). https://github.com/pyserial/pyserial
- Windows native APIs: part of Windows, not redistributed here.
- `Quellcode/trace.json`: historical serial protocol frames used as regression/demo fixtures, not a vendor executable. Before publication the maintainer must verify rights to redistribute the fixture; no original vendor program, DLL, driver installer or disassembly is included.
- Branding and source-derived diagrams are supplied for this project. The historical screenshot is maintainer-provided; the example report contains simulated values.

This inventory is not a legal clearance opinion. In particular, check interoperability/reverse-engineering rights for the protocol and all redistributed assets before making the repository public. Do not upload proprietary vendor programs or private test logs.
