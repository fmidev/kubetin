# Changelog

## [1.11.0](https://github.com/fmidev/kubetin/compare/v1.10.0...v1.11.0) (2026-12-17)


### Features

* **cluster:** watch Rancher Fleet bundles on manager clusters ([#113](https://github.com/fmidev/kubetin/issues/113)) ([65f7e7c](https://github.com/fmidev/kubetin/commit/65f7e7cdf8b1a0793c0644a3849b28956441726c))
* **ui:** Rancher Fleet bundles view on key 7 ([#115](https://github.com/fmidev/kubetin/issues/115)) ([c9873a0](https://github.com/fmidev/kubetin/commit/c9873a057fe81511a1a5d3a657836fc4673052e6))

## [1.10.0](https://github.com/fmidev/kubetin/compare/v1.9.0...v1.10.0) (2026-09-12)


### Features

* **ui:** add a per-cluster dashboard on F3 ([#81](https://github.com/fmidev/kubetin/issues/81)) ([2f491ac](https://github.com/fmidev/kubetin/commit/2f491ac234a996386b7fd581facaa4194e60944d))
* **ui:** collect the history the cluster dashboard needs ([#80](https://github.com/fmidev/kubetin/issues/80)) ([3f130b5](https://github.com/fmidev/kubetin/commit/3f130b59a5630341d4e3e818c9e9df9018bea627))


### Bug Fixes

* address F1 fleet dashboard review findings ([#110](https://github.com/fmidev/kubetin/issues/110)) ([df14efd](https://github.com/fmidev/kubetin/commit/df14efded764791e943266e8928cdf15788b1994))
* address pod and deployment dashboard review findings ([#112](https://github.com/fmidev/kubetin/issues/112)) ([b98e9d3](https://github.com/fmidev/kubetin/commit/b98e9d38050ce508aaa813f95a3f36bb87441a00))
* address startup and pod-view review findings ([#111](https://github.com/fmidev/kubetin/issues/111)) ([054e1d6](https://github.com/fmidev/kubetin/commit/054e1d6f146d1312e5faee7feb174249f11edc0d))
* bound network scrapes and report partial coverage ([#103](https://github.com/fmidev/kubetin/issues/103)) ([cff60a1](https://github.com/fmidev/kubetin/commit/cff60a1c79becb276b8623dde3a5c420ba823802))
* coalesce watcher events without losing resource state ([#98](https://github.com/fmidev/kubetin/issues/98)) ([b150dab](https://github.com/fmidev/kubetin/commit/b150dab271baeb14a51177271962bd49e22f5058))
* expire stale network measurements ([#104](https://github.com/fmidev/kubetin/issues/104)) ([832c748](https://github.com/fmidev/kubetin/commit/832c7489d092217ee97b27d8e22ea2c0a932fa7e))
* isolate drain operations across startup and progress ([#109](https://github.com/fmidev/kubetin/issues/109)) ([9c40376](https://github.com/fmidev/kubetin/commit/9c40376f41bec33866df8f5b36d98f3d10bcb787))
* keep kubeconfig context identities distinct ([#100](https://github.com/fmidev/kubetin/issues/100)) ([1f47b6f](https://github.com/fmidev/kubetin/commit/1f47b6ffc7a6ece4ce1883d805b7b4827c614d8d))
* prevent retained logs from replaying on reconnect ([#105](https://github.com/fmidev/kubetin/issues/105)) ([6f4b84a](https://github.com/fmidev/kubetin/commit/6f4b84af2be36d4b48cbe3348c128d88421b7413))
* refuse unsafe pods before draining a node ([#96](https://github.com/fmidev/kubetin/issues/96)) ([74cbcad](https://github.com/fmidev/kubetin/commit/74cbcadfa16cd96db34b8102cdef47bbf61343cf))
* reject stale modal request results ([#108](https://github.com/fmidev/kubetin/issues/108)) ([0feecf2](https://github.com/fmidev/kubetin/commit/0feecf2914f1878651eb08d30f9979d6f935ec86))
* resolve deployment logs with the full label selector ([#106](https://github.com/fmidev/kubetin/issues/106)) ([f225835](https://github.com/fmidev/kubetin/commit/f225835cede5afb294b1d8181ed1d3e20026be48))
* synchronize cluster focus with watcher generations ([#99](https://github.com/fmidev/kubetin/issues/99)) ([5035e5b](https://github.com/fmidev/kubetin/commit/5035e5b8a59bbb99bfd8057ea908acd273041b3e))
* **ui:** keep the pinned version visible in the dashboard IMAGE column ([#77](https://github.com/fmidev/kubetin/issues/77)) ([d9c121e](https://github.com/fmidev/kubetin/commit/d9c121e602420e6e634fdecf88f384163540acfb))
* wait for pod termination before completing drain ([#97](https://github.com/fmidev/kubetin/issues/97)) ([85df735](https://github.com/fmidev/kubetin/commit/85df7358a7e0fb4d1abff649df1ba1ca3a97c774))


### Performance Improvements

* cache table ordering and skip hidden panes ([#101](https://github.com/fmidev/kubetin/issues/101)) ([80dc26f](https://github.com/fmidev/kubetin/commit/80dc26f057a4115d567e784592c4e4f53dac25f9))
* index streamed log search incrementally ([#102](https://github.com/fmidev/kubetin/issues/102)) ([2adbaed](https://github.com/fmidev/kubetin/commit/2adbaed4805ec976a3af755e06d8bce0d68d15a1))

## [1.9.0](https://github.com/fmidev/kubetin/compare/v1.8.1...v1.9.0) (2026-09-01)


### Features

* on-demand cluster detail in the fleet dashboard ([#73](https://github.com/fmidev/kubetin/issues/73)) ([3fa04d0](https://github.com/fmidev/kubetin/commit/3fa04d0d28a1c83449aade2707fb734644ed65c4))
* **probe:** collect fleet-wide health signals ([#71](https://github.com/fmidev/kubetin/issues/71)) ([4d8a2e6](https://github.com/fmidev/kubetin/commit/4d8a2e63c260524a140d767d69db7a682559e123))
* show pod memory limits and % of limit used ([#70](https://github.com/fmidev/kubetin/issues/70)) ([b04ff1d](https://github.com/fmidev/kubetin/commit/b04ff1dbfdfa5a191a9537c6b1188b150b98e118))
* **ui:** adaptive-triage fleet dashboard + sidebar alert badges ([#72](https://github.com/fmidev/kubetin/issues/72)) ([3e9d13b](https://github.com/fmidev/kubetin/commit/3e9d13b067f1d673300cdf3e3794502ce97d8abb))


### Bug Fixes

* fit the Namespace table to the pane ([#69](https://github.com/fmidev/kubetin/issues/69)) ([be98021](https://github.com/fmidev/kubetin/commit/be98021a267131408c0c0c3ceb7bd224fdf9a0db))
* probe deadlines per call, and stop demoting on timeouts ([#67](https://github.com/fmidev/kubetin/issues/67)) ([5e72b5e](https://github.com/fmidev/kubetin/commit/5e72b5eef1370cdbd0e7195948d745c5f5d40e25))
* **ui:** assign dashboard log cmds before returning the mutated model ([#75](https://github.com/fmidev/kubetin/issues/75)) ([da31dc5](https://github.com/fmidev/kubetin/commit/da31dc5af77d61ae71ef74ee04ed44317eee4f21))

## [1.8.1](https://github.com/fmidev/kubetin/compare/v1.8.0...v1.8.1) (2026-08-30)


### Bug Fixes

* act on the selected pod in the dashboard's action menu ([#61](https://github.com/fmidev/kubetin/issues/61)) ([70fdaee](https://github.com/fmidev/kubetin/commit/70fdaeef4a690118ca9e6e25be4bda1fd217f9a2))
* colour node container dots by state, not readiness ([#64](https://github.com/fmidev/kubetin/issues/64)) ([4b7a55d](https://github.com/fmidev/kubetin/commit/4b7a55db906230fe23a8c7fe43245dfda6467f50))
* Tab cluster cycling order + remember the last cluster ([#65](https://github.com/fmidev/kubetin/issues/65)) ([cb32e31](https://github.com/fmidev/kubetin/commit/cb32e31691835ee49dd5c643e13d3677c6f16ab3))

## [1.8.0](https://github.com/fmidev/kubetin/compare/v1.7.0...v1.8.0) (2026-08-30)


### Features

* events become a lens, not a view ([#50](https://github.com/fmidev/kubetin/issues/50)) ([b70192f](https://github.com/fmidev/kubetin/commit/b70192fbfd436177bcf3b0077464009885b3b760))
* scrollable help, and `l` for logs ([#51](https://github.com/fmidev/kubetin/issues/51)) ([e723185](https://github.com/fmidev/kubetin/commit/e7231855784bc087155b13889ab59cfdee0d9e92))


### Bug Fixes

* don't exit silently when no cluster is reachable at startup ([#58](https://github.com/fmidev/kubetin/issues/58)) ([2c21274](https://github.com/fmidev/kubetin/commit/2c21274640e6c8646280473469dab1b76d13d24c))
* let the stacked dashboard's log pane fill a tall window ([#54](https://github.com/fmidev/kubetin/issues/54)) ([8a4eeda](https://github.com/fmidev/kubetin/commit/8a4eeda0d1de7425ecf09e6d66b97f4458a974ea))
* scroll the focused pane in the stacked dashboard ([#56](https://github.com/fmidev/kubetin/issues/56)) ([deeec37](https://github.com/fmidev/kubetin/commit/deeec3741d28f8822aed443ce5769585edf3dd11))
* stop pod log colours from corrupting the screen ([#59](https://github.com/fmidev/kubetin/issues/59)) ([4ee0f65](https://github.com/fmidev/kubetin/commit/4ee0f653bb816491ee8be5cd74f2abe68ff41ed2))


### Performance Improvements

* format only the event rows the pane displays ([#57](https://github.com/fmidev/kubetin/issues/57)) ([ac9f273](https://github.com/fmidev/kubetin/commit/ac9f273252d4b4860de97c0fc753561237a75182))

## [1.7.0](https://github.com/fmidev/kubetin/compare/v1.6.0...v1.7.0) (2026-08-26)


### Features

* hide the cluster rail when it earns nothing ([#47](https://github.com/fmidev/kubetin/issues/47)) ([555bb72](https://github.com/fmidev/kubetin/commit/555bb72aedacf051b79e0abdee54101442c8b32a))
* services and ingresses views ([#49](https://github.com/fmidev/kubetin/issues/49)) ([dd296e8](https://github.com/fmidev/kubetin/commit/dd296e8f5756b53a56673d7213628215a9f1028f))

## [1.6.0](https://github.com/fmidev/kubetin/compare/v1.5.0...v1.6.0) (2026-08-26)


### Features

* project richer pod/deployment fields from informers ([#39](https://github.com/fmidev/kubetin/issues/39)) ([16ca9dc](https://github.com/fmidev/kubetin/commit/16ca9dca39513b6743d5a88455563a5c5666d8cc))
* status dashboard for deployments ([#41](https://github.com/fmidev/kubetin/issues/41)) ([fa6c147](https://github.com/fmidev/kubetin/commit/fa6c147920348a9c3eb69d63508265344ff7c016))
* status dashboard for pods ([#40](https://github.com/fmidev/kubetin/issues/40)) ([5d3711b](https://github.com/fmidev/kubetin/commit/5d3711bc579e76fec334e72b3db74911786c7ee7))


### Bug Fixes

* stop informer updates blanking pod CPU/MEM and network rates ([#42](https://github.com/fmidev/kubetin/issues/42)) ([59215f1](https://github.com/fmidev/kubetin/commit/59215f19b1e80cfd8c648fb4ceb82cd72100a878))

## [1.5.0](https://github.com/fmidev/kubetin/compare/v1.4.0...v1.5.0) (2026-06-15)


### Features

* responsive table columns — degrade on narrow panes, grow on wide ([#37](https://github.com/fmidev/kubetin/issues/37)) ([f4f8353](https://github.com/fmidev/kubetin/commit/f4f8353c83f30d83ea0b4369a188b77c672023d5))

## [1.4.0](https://github.com/fmidev/kubetin/compare/v1.3.0...v1.4.0) (2026-05-12)


### Features

* OpenShift Project view (closes [#29](https://github.com/fmidev/kubetin/issues/29)) ([#35](https://github.com/fmidev/kubetin/issues/35)) ([be4617d](https://github.com/fmidev/kubetin/commit/be4617d462d49806347b985f0b8ad0da3bdf89ca))

## [1.3.0](https://github.com/fmidev/kubetin/compare/v1.2.0...v1.3.0) (2026-05-12)


### Features

* namespace listing view with action menu ([#28](https://github.com/fmidev/kubetin/issues/28)) ([63bac1c](https://github.com/fmidev/kubetin/commit/63bac1c73a0db9054f3ea5729b1d111665e45af6))
* node cordon / uncordon / drain from the action menu ([#25](https://github.com/fmidev/kubetin/issues/25)) ([a9721a4](https://github.com/fmidev/kubetin/commit/a9721a414be27d5fec5b187413c8a689355927d8))
* per-namespace resource counts (PODS / DEP / WRN) ([#31](https://github.com/fmidev/kubetin/issues/31)) ([783c156](https://github.com/fmidev/kubetin/commit/783c1565e1ff772e3ef74a00ca5591162297d5e8))
* RBAC visibility — overlay + inline action-menu state ([#33](https://github.com/fmidev/kubetin/issues/33)) ([8e59c6b](https://github.com/fmidev/kubetin/commit/8e59c6b424ef0d2102e47e207e51e9afe7ad823b))
* redesign action menu — colourful layout + floating overlay ([#34](https://github.com/fmidev/kubetin/issues/34)) ([aa656eb](https://github.com/fmidev/kubetin/commit/aa656eb5b87e7d0a3f88f4d677256f3808c5e342))
* sortable columns in the namespace view ([#32](https://github.com/fmidev/kubetin/issues/32)) ([3e40ec2](https://github.com/fmidev/kubetin/commit/3e40ec2f26c59d4fdf9477e30ca4454e911f33f6))

## [1.2.0](https://github.com/fmidev/kubetin/compare/v1.1.0...v1.2.0) (2026-05-11)


### Features

* exec into a container from the action menu ([#24](https://github.com/fmidev/kubetin/issues/24)) ([ca7f13a](https://github.com/fmidev/kubetin/commit/ca7f13a750a12687b53e1425284b7e52bab64d69))
* scoped events view from the action menu ([#9](https://github.com/fmidev/kubetin/issues/9)) ([fca8055](https://github.com/fmidev/kubetin/commit/fca8055763a24732caf48a18a21e55c91ef860d4))


### Bug Fixes

* sort events by LastSeen, stable, with Reason tie-breaker ([#10](https://github.com/fmidev/kubetin/issues/10)) ([7641f60](https://github.com/fmidev/kubetin/commit/7641f60088ad9fc86cf4ce7786892bb6404d7252))

## [1.1.0](https://github.com/fmidev/kubetin/compare/v1.0.0...v1.1.0) (2026-05-10)


### Features

* thin separators under top bar and between sidebar clusters ([#5](https://github.com/fmidev/kubetin/issues/5)) ([7f6c8a5](https://github.com/fmidev/kubetin/commit/7f6c8a572a928a81789059879620fc095d752fdc))


### Bug Fixes

* keep selection highlight on across the whole row ([#4](https://github.com/fmidev/kubetin/issues/4)) ([af24d6d](https://github.com/fmidev/kubetin/commit/af24d6d781009760fa86ab34094dcee9c06c3b1b))
* prompt to re-trust changed kubeconfigs instead of warning ([#2](https://github.com/fmidev/kubetin/issues/2)) ([b950234](https://github.com/fmidev/kubetin/commit/b9502348edf4150fd3a4526e764f3478c651966a))
* use unix.Dup2 so linux/arm64 release build links ([#6](https://github.com/fmidev/kubetin/issues/6)) ([9892d7d](https://github.com/fmidev/kubetin/commit/9892d7d98ff52c2ed05811b8924360a145f80937))
