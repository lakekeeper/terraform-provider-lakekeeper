# Changelog


## [0.6.0](https://github.com/lakekeeper/terraform-provider-lakekeeper/compare/v0.5.0...v0.6.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* build the API client layer on lakekeeper/go-lakekeeper ([#25](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/25))
* move server, warehouse and role assignments onto the assignment module ([#15](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/15))
* reconcile assignments against the server via a shared assignment module ([#14](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/14))

### Features

* add generic table resource and data sources ([#80](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/80)) ([5f25ca4](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5f25ca4845f46cf18be96e402261b2f069241f06))
* add project, warehouse and namespace list data sources ([#51](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/51)) ([3d2fc15](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/3d2fc15bf3a2e5620e22b223a68bb3f94961cbfb))
* add protection resources for tables, views and generic tables ([#79](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/79)) ([bff8622](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/bff86223595f86d1f4eff471e2a1878e2a1b3757))
* build the API client layer on lakekeeper/go-lakekeeper ([#25](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/25)) ([ef579ef](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/ef579ef84db64a3bf039d0d039049ad48781dbb9))
* move server, warehouse and role assignments onto the assignment module ([#15](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/15)) ([e3880db](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e3880db20f35fd0cdbd9c663e61553128a7cec11))
* reconcile assignments against the server via a shared assignment module ([#14](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/14)) ([a5c07dd](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/a5c07dd338fb7d7d9b43d83ed3297adfb2454d4f))
* resolve roles by exact project-scoped name ([#50](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/50)) ([005f15d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/005f15d7d2e6e99cf008c49184fffe7a9e1d052e))
* support tag grants in assignments ([#43](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/43)) ([02605ac](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/02605ac3ceed904808bb59acec2698d19a9b0847))
* support the write privilege in assignments ([#37](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/37)) ([afea25b](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/afea25b6d9dd894592a92e1260d0e9cc19d21c1d))
* support token and Kubernetes service account authentication ([#129](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/129)) ([0ac2b6c](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/0ac2b6c559374b9467cce4554168ce1212ba59d3))
* **user:** update in place and add user and role lookups ([#126](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/126)) ([5d401de](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5d401de58e2076b42d9e3fc9aece8cb95b11fe24))
* **warehouse:** support write-only storage credentials ([#100](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/100)) ([2b4ed12](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/2b4ed12d11c75934b99dec7f5a2f76ecfc030220))


### Bug Fixes

* **api:** return api.Error for responses the client cannot use ([#89](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/89)) ([6492fd0](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/6492fd0e122f5817b7e8a91c669022a579cd2334))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 0356f14 ([#119](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/119)) ([5da1eaf](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5da1eaf3d8faf4af22c7d776f132c0b59a1d9cea))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 0853a9f ([#97](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/97)) ([48d9c00](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/48d9c00cb77ecddf2a164a7fae14e2187a6eadf1))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 2a69eb9 ([#59](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/59)) ([5615fe7](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5615fe7192cc0af3c4276a9f6cd8d399f2962be8))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 497e094 ([#123](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/123)) ([5c190c4](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5c190c42b5264bb5b23f905d4497a85a79597bf3))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 655f4a3 ([#83](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/83)) ([43fa56d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/43fa56d9f280a82065674b61688f179ce3fcb7e8))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 6666597 ([#111](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/111)) ([2f36435](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/2f364359501ecfd7df51a69edcc63e60353fb323))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 66a521d ([#139](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/139)) ([92743a3](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/92743a352d5052417464bcf56cbd40eaaee8cf61))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 7bc94e6 ([#93](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/93)) ([2c24bd0](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/2c24bd082c8abd4f1fb91c293a32d80d637be693))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 7c8591b ([#115](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/115)) ([aa0c478](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/aa0c47884ced1328cfff1ddd5b81e0ab7686a33a))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 83955af ([#75](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/75)) ([01f3c59](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/01f3c59e84fb92a63a8cc86c68b9aaad47b5946e))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to 8967759 ([#92](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/92)) ([1ea4cba](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/1ea4cbaf7307a8a869ab31a6339c498fad3f8d93))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to c8e8148 ([#26](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/26)) ([00766d7](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/00766d7555599fdb0792d4f89ba816a4f0b8e7d0))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to ccc7047 ([#109](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/109)) ([66e8e4b](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/66e8e4b5410d9f8aa39d8cd822a563d30a8ee411))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to d08a4e8 ([#29](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/29)) ([818d14a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/818d14a3b266544a115816c625534ef1c51e172f))
* **deps:** update github.com/lakekeeper/go-lakekeeper digest to e15371b ([#53](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/53)) ([f5e137d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/f5e137d9dc85cd4ca4c69d0e0abea71da455808b))
* **deps:** update module github.com/apache/iceberg-go to v0.8.0 ([#98](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/98)) ([7d7e79d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/7d7e79d862dcc390b0d11e1a725e1d6b0221bb36))
* **deps:** update module golang.org/x/oauth2 to v0.38.0 ([#24](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/24)) ([8759970](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/875997023aeae2c75c13f5585cd7fb6453a0191b))
* list the actual remote_signing_url_style values in data source and S3 guide docs ([#19](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/19)) ([d6a9543](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/d6a95435864cf1d7bcd17c4605dd39edecc99e13))
* **namespace:** escape each level of the namespace path ([#44](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/44)) ([fdd863b](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/fdd863bdf2fe99506fa17a4d15b4498b755fd851))
* **namespace:** keep a namespace in state when the caller cannot see it ([#54](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/54)) ([34ac04d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/34ac04d1900e804a26302f65a96ac6359a9ee6de))
* **provider:** validate internal ID format in splitInternalID to prevent panic ([#62](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/62)) ([1531783](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/1531783502da6feb09cfb48e64f97e06584563e9))
* remove objects deleted outside Terraform from state ([#47](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/47)) ([9720022](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/9720022661112a4ec61d1fd7eda9fa303490fb96))
* replace resources when their identity changes ([#45](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/45)) ([b662618](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/b6626185e50e753c61135a3a2274d6aab8f60a80))
* **user:** revive a soft-deleted user on create ([#125](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/125)) ([5ee9606](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5ee96069018651991b8db2e4951e289d99d81672))
* **warehouse:** do not force deletion of protected warehouses ([#42](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/42)) ([3754f63](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/3754f634039c72ed4e6ef1e88421a738f0f4acab))


### Documentation

* add architecture diagrams ([#20](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/20)) ([687e757](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/687e75779cd383161da6aabb3fcd1b350c531133))
* add contributor guides ([#21](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/21)) ([5323b8f](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5323b8f7739681ca8ab52e7741116580494ef4f6))
* **architecture:** fix diagram citations after [#79](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/79) and [#89](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/89) ([#94](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/94)) ([e1246a6](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e1246a6f711f85bc3af6bd06c9ff15966c026435))
* **architecture:** point the diagram citations at the current code ([#86](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/86)) ([c897f09](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/c897f0979b2d4b61c810c85dd1c7ae7a98da7928))
* point graphify users to the agent setup ([#58](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/58)) ([7dbf0cc](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/7dbf0cc69ac12577c734171dbf44193cef31126a))
* update agent guidance on make lint and the verify skill ([#151](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/151)) ([114a6a9](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/114a6a9a59c39800c5b5115dc4feda1728c720f4))


### Miscellaneous Chores

* add CODEOWNERS ([#105](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/105)) ([1fd5b31](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/1fd5b31e6c0215ae812a9c28e2a2bbfc6aca15d6))
* add optional graphify knowledge graph setup ([#6](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/6)) ([05fa237](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/05fa237abbcf6ac4b0f2c4a78f4cfbd4b460bcdc))
* always fully rebuild the graphify graph ([#61](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/61)) ([1d9a209](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/1d9a209502ec5ee9c48c2fab0634b34f346a81b9))
* **claude:** allow --force-with-lease pushes to development branches ([#136](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/136)) ([e50ed1d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e50ed1d28f2a5dfb0e783951b390b7085270044b))
* clean up SDK-switch leftovers in the API client ([#114](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/114)) ([665279d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/665279d53380b448361235339cc406fa6a1c9c1e))
* **deps:** update actions/create-github-app-token action to v3.5.0 ([#143](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/143)) ([532e349](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/532e34986c40e925289de60c8177863a123f270b))
* **deps:** update actions/setup-go action to v7.1.0 ([#48](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/48)) ([7e9396a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/7e9396a093221f05bf1759e540af3550ef4a64ef))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.2 ([#13](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/13)) ([2cc800c](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/2cc800c88a231ffe4ae6b723f90174de27a8f669))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.3 ([#76](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/76)) ([90e1190](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/90e1190d02509c1cf9daf49badbc2af95815e24c))
* **deps:** update amannn/action-semantic-pull-request action to v6.1.4 ([#87](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/87)) ([5bc6e10](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/5bc6e10229cc05ef7fe865be1201b0c968a7c2f6))
* **deps:** update crazy-max/ghaction-import-gpg action to v7.1.0 ([#106](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/106)) ([1992762](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/199276261adad13f261022ccc04d77feef72fe29))
* **deps:** update dependency goreleaser/goreleaser to v2.20.0 ([#10](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/10)) ([db0ae45](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/db0ae455817c4f7756c5036251cdec656591f148))
* **deps:** update dependency goreleaser/goreleaser to v2.20.1 ([#28](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/28)) ([964eca5](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/964eca5f2f6a6d88799a9517d9387b2d3e4e7b23))
* **deps:** update dependency goreleaser/goreleaser to v2.20.2 ([#32](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/32)) ([6f57c66](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/6f57c664cf5ac2a3aa05ac0dc857eb3599a49fd2))
* **deps:** update dependency goreleaser/goreleaser to v2.20.3 ([#60](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/60)) ([4f40ac1](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/4f40ac1e0c6767d945e290eb89e4828e1d5a1147))
* **deps:** update dependency goreleaser/goreleaser to v2.20.4 ([#102](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/102)) ([da72431](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/da724317aa53cc3286dbc5b35d57f1adf534b344))
* **deps:** update dependency goreleaser/goreleaser to v2.20.6 ([#120](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/120)) ([f9dbea9](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/f9dbea9d245a29e064fc4f1c43be8b062481cf96))
* **deps:** update dependency goreleaser/goreleaser to v2.20.7 ([#150](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/150)) ([a5d3d28](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/a5d3d28e6f0340e57af964e4eecac359b0be6ea5))
* **deps:** update dependency graphifyy to v0.9.103 ([#17](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/17)) ([e57c98c](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e57c98ccb7006d5b5ed4005136d20f68b366054c))
* **deps:** update dependency graphifyy to v0.9.104 ([#22](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/22)) ([39bbcdc](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/39bbcdc4baea96c1bca1b583222c9958ad567613))
* **deps:** update dependency graphifyy to v0.9.105 ([#23](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/23)) ([e54cd2d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e54cd2db2e3a280ec9b7be4be3cac32915902468))
* **deps:** update dependency graphifyy to v0.9.106 ([#27](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/27)) ([fb04b70](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/fb04b70be0725b306f9cf3dd9bf0f1767b38fcf5))
* **deps:** update dependency graphifyy to v0.9.107 ([#31](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/31)) ([679174e](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/679174ece427547ebf826050d265235e4f9b10e5))
* **deps:** update dependency graphifyy to v0.9.108 ([#33](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/33)) ([8323790](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/8323790c6317e6737a4e52144ffd86dcbac4d844))
* **deps:** update dependency graphifyy to v0.9.109 ([#34](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/34)) ([e525089](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e525089cc5ab360a8cc101ef0c74ff13de02c1ef))
* **deps:** update dependency graphifyy to v0.9.111 ([#35](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/35)) ([3c04b3e](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/3c04b3edc18ec6379183b4307e412aee21485c53))
* **deps:** update dependency graphifyy to v0.9.112 ([#49](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/49)) ([2dae746](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/2dae746a11752532d5f8aaede314a339a1d0fd17))
* **deps:** update dependency graphifyy to v0.9.113 ([#56](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/56)) ([90e409c](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/90e409cec346324014b53debcb5ac165992eec1f))
* **deps:** update dependency graphifyy to v0.9.114 ([#77](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/77)) ([8426d89](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/8426d89a938da647f3f471c6d0a2213f7948953d))
* **deps:** update dependency graphifyy to v0.9.118 ([#84](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/84)) ([1bf3400](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/1bf34003fd77079d7a26bbac28b548bd5e1e21f0))
* **deps:** update dependency graphifyy to v0.9.119 ([#91](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/91)) ([b8aac56](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/b8aac56a66e2883e876f8603ea458e2ddc7806ba))
* **deps:** update dependency graphifyy to v0.9.121 ([#96](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/96)) ([28b03ca](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/28b03cac845a0306cb9c438dfe5900ee9b7bfaf0))
* **deps:** update dependency graphifyy to v0.9.128 ([#110](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/110)) ([f00c891](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/f00c891d15e3ff97a3f556c283e7af6b4949ab53))
* **deps:** update dependency graphifyy to v0.9.129 ([#112](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/112)) ([43c8c2f](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/43c8c2f754e848669f1486c6e28515e5e27e2660))
* **deps:** update dependency graphifyy to v0.9.130 ([#122](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/122)) ([592f303](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/592f303343ce307063c36f972991e90e1e794691))
* **deps:** update dependency graphifyy to v0.9.131 ([#141](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/141)) ([ab1cdfd](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/ab1cdfd89b18aea62f4c2f0c98e58b23c74203d2))
* **deps:** update dependency graphifyy to v0.9.132 ([#148](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/148)) ([72592d2](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/72592d20364828c60653c4e7cbe351ee5b8c4cf4))
* **deps:** update dependency graphifyy to v0.9.133 ([#152](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/152)) ([305735d](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/305735dc901448a6fd7e3fbab26c368568dbc583))
* **deps:** update dependency graphifyy to v0.9.136 ([#157](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/157)) ([af0305a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/af0305a95bd593d17230f5caa78d9bd37cfca16e))
* **deps:** update dependency zizmor to v1.32.0 ([#8](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/8)) ([866a7ec](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/866a7eca289d010633ef32679fdbfe4862112ae1))
* **deps:** update dependency zizmor to v1.33.0 ([#81](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/81)) ([66aab2a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/66aab2aef6e54e937ef9aba0b6822e226d897035))
* **deps:** update docker.io/rustfs/rustfs docker tag to v1.0.6 ([#88](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/88)) ([9b86e61](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/9b86e61e7c56823d2447af2f26d04d4586d6bbe1))
* **deps:** update docker.io/rustfs/rustfs docker tag to v1.0.7 ([#95](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/95)) ([caeffda](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/caeffdabd63c03e881825b548f0787e0380a881a))
* **deps:** update docker.io/rustfs/rustfs docker tag to v1.1.0 ([#144](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/144)) ([d794bcc](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/d794bcca27c6a6ccc1f22e45916629d1ec13a4dd))
* **deps:** update googleapis/release-please-action action to v5.0.1 ([#113](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/113)) ([13271ee](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/13271eeae2eb3d303c46bd8effdf9331d1c1154b))
* **deps:** update googleapis/release-please-action action to v5.0.2 ([#117](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/117)) ([4ca063e](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/4ca063ed721586ac2ff5c4002d02a1f8b1e8f901))
* **deps:** update googleapis/release-please-action action to v5.0.3 ([#127](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/127)) ([d16376e](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/d16376e2395b77765abbc515ee43dd88680393f7))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#142](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/142)) ([4da5f5b](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/4da5f5b0b0a1e39072102069e638261fd61a8521))
* **deps:** update lycheeverse/lychee docker tag to v0.25.0 ([#158](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/158)) ([8f7d407](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/8f7d40778b4455749cfbe11974f1c58df476cdb6))
* **deps:** update marocchino/sticky-pull-request-comment action to v4 ([#121](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/121)) ([a3d1974](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/a3d1974def864cefa0f09053f2c5c7d761f2773c))
* **deps:** update marocchino/sticky-pull-request-comment action to v4.0.2 ([#137](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/137)) ([73fa5f6](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/73fa5f69475f5549f9cfc22ed6859a692d547179))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.16.0 ([#116](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/116)) ([0661acd](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/0661acdd8d7499d237e19cfb6fc82f211d9f7967))
* **deps:** update module mvdan.cc/sh/v3 to v3.15.0 ([#104](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/104)) ([f93f551](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/f93f551b723db7499f286502956392fd4d0ef519))
* **deps:** update openfga/openfga docker tag to v1.23 ([#78](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/78)) ([014aac4](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/014aac4fdfeb75f7c8a6b01559ac3e4a1ee6b0f7))
* **deps:** update postgres docker tag to v19 ([#57](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/57)) ([8caa8af](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/8caa8afec7c87af02b2025e91ba8cce14605bf64))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.8.2 ([#18](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/18)) ([ae700b8](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/ae700b87f3b4c4db3baef23a1f16f22be75f85eb))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.8.3 ([#138](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/138)) ([ddc743a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/ddc743ae1c1b305894599fd1fc79de5693db544d))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.8.4 ([#149](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/149)) ([a00087a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/a00087a6aed667a7c899caf5c9e9bd5e2c2ab057))
* **deps:** update terraform monorepo to v1.17.2 ([#30](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/30)) ([836a053](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/836a053c44d7c91915018df7c6ac1d28d8962fad))
* **deps:** update terraform monorepo to v1.17.3 ([#103](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/103)) ([7f11664](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/7f1166472aa927db00dc3975c2bbf14d9b4395f0))
* **deps:** update zizmorcore/zizmor-action action to v0.8.1 ([#7](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/7)) ([e15733a](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/e15733af0419be79e4a73c7408fa939f0d3cf7af))
* **deps:** update zizmorcore/zizmor-action action to v0.9.0 ([#82](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/82)) ([d436a09](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/d436a09505e25a54a6ec7db612059c903887f615))
* **deps:** update zizmorcore/zizmor-action action to v0.9.2 ([#85](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/85)) ([54dc726](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/54dc72693cf90dc614ae0b4990a05a842d5a979e))
* move warehouse schemas, models and conversions into a warehouse module ([#16](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/16)) ([01c036b](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/01c036bef3bf63e1290e1f539fcaa9c977429af9))
* **renovate:** run go mod tidy after Go module updates ([#108](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/108)) ([73c8b06](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/73c8b061b31282d2f1c4e289af28b5aa8ff17bf9))
* run release-please with a GitHub App token instead of a PAT ([#118](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/118)) ([157569c](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/157569c76bc3be4ffa917fc911efe92fa9ad82e3))
* wrap the Lakekeeper Go SDK in an internal api client layer ([#12](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/12)) ([d79cee0](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/d79cee0147a10f968476dfdae3482cf133978cd4))

## [0.5.0](https://github.com/lakekeeper/terraform-provider-lakekeeper/compare/v0.4.12...v0.5.0) (2026-11-04)


### ⚠ BREAKING CHANGES

* move provider to lakekeeper org and prepare repo for contributors ([#1](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/1))

### Features

* move provider to lakekeeper org and prepare repo for contributors ([#1](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/1)) ([c387698](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/c38769884d9c7d1fb256b13b0d58bdf29708467d))


### Miscellaneous Chores

* **deps:** update dependency terraform to v1.17.1 ([#332](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/332)) ([fe1d9ef](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/fe1d9efd4ce3177a9840ce6204d8cf23ef29ee90))
* rename Go module to github.com/lakekeeper/terraform-provider-lakekeeper ([#4](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/4)) ([fe005ae](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/fe005aea3efa67cce4b8656b1ce7ccea3d493c2c))
* stop enforcing lowercase PR title subjects ([#3](https://github.com/lakekeeper/terraform-provider-lakekeeper/issues/3)) ([7bbdaae](https://github.com/lakekeeper/terraform-provider-lakekeeper/commit/7bbdaae9a2de61d0135c50242d160b6accc6cbae))

## [0.4.12](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.11...v0.4.12) (2026-10-24)


### Bug Fixes

* **deps:** Update dependencies ([#282](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/282)) ([3313b7f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3313b7f7208774e5ab224766dc9199ba376f0290))

## [0.4.11](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.10...v0.4.11) (2026-10-24)


### Features

* manage namespace role assignments and managed access ([#330](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/330)) ([f1da193](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f1da193c5446052c57a98b4893c9d61b89695f01))


### Bug Fixes

* **deps:** update module github.com/apache/iceberg-go to v0.7.0 ([#327](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/327)) ([1189b54](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1189b54d81cd21c2ca48d67f42c11821b54ce620))
* **deps:** update module golang.org/x/oauth2 to v0.37.0 ([#320](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/320)) ([8240f19](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8240f19830cc585b55fefb64a3e94b50fc371a77))


### Miscellaneous Chores

* **deps:** bump google.golang.org/grpc ([#321](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/321)) ([4fbbeb6](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4fbbeb64b24d5946a3ee11efa1b804ae1fe4a9b0))
* **deps:** update dependency terraform to v1.17.0 ([#322](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/322)) ([7e87579](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/7e87579a4b02979c9efb36e21243583fd85ff444))
* **deps:** update goreleaser/goreleaser-action action to v7.3.0 ([#329](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/329)) ([84cae7f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/84cae7fc8771e3d9378560158b5a92a0d7a244a4))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.12.2 ([#285](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/285)) ([8ec085c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8ec085cebb2e6d2ac01bae6269c6ffc24bcacfef))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.13.2 ([#319](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/319)) ([2742953](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/27429538c5c73183ed9608cf29e35482eb9f3408))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.14.0 ([#325](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/325)) ([4590727](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4590727ff61df550582219d569d3b0c35e285d81))
* **deps:** update module mvdan.cc/sh/v3 to v3.14.1 ([#318](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/318)) ([43a1dd9](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/43a1dd94fb0feab66bfb6144f6f75242f4cf0b29))
* **deps:** update openfga/openfga docker tag to v1.19 ([#317](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/317)) ([987ecf9](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/987ecf9326c08b0280d661e67a12e6e0ee0fb2ad))
* **deps:** update openfga/openfga docker tag to v1.21 ([#324](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/324)) ([26996d0](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/26996d079b15dab6641a04f8d48966af0af86b06))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.7.1 ([#315](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/315)) ([c381514](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c38151438c75ca46d1d6fffbab73576886da7291))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.8.0 ([#326](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/326)) ([3bb261d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3bb261d6101b5e2077c8957fea602d3f0f24124c))
* **deps:** update thehanimo/pr-title-checker action to v2 ([#328](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/328)) ([c25e2ef](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c25e2efde116aa95a1f50ec0620e97364b595d2f))

## [0.4.10](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.9...v0.4.10) (2026-07-31)


### Miscellaneous Chores

* **deps:** Update dependencies ([#311](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/311)) ([6310b66](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/6310b66efdf118498dc1b6568aca377ffd2f60b7))

## [0.4.9](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.8...v0.4.9) (2026-07-23)


### Bug Fixes

* **warehouse:** persist ID to state right after create ([#305](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/305)) ([9a4ae0e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/9a4ae0e615fb1b3ca9e0622acb19fc09deaebe45))
* **warehouse:** tolerate 404 from managed-access endpoint on allowall backends ([#306](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/306)) ([9471754](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/947175492becb8086a4b40b69f0e216a61c20740))


### Miscellaneous Chores

* **deps:** bump the go_modules group across 1 directory with 2 updates ([#310](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/310)) ([2823fd5](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2823fd556acc32bd33bde22612b96a1d52d069f4))
* **deps:** update actions/checkout action to v7 ([#304](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/304)) ([a41da5d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/a41da5de0916aa2c14ff1f398a94cf8f9de4a055))
* **deps:** update actions/labeler action to v7 ([#307](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/307)) ([fbdedee](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/fbdedee24fc5588d611409a1860f3ac146dda2fc))
* **deps:** update actions/setup-go action to v7 ([#309](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/309)) ([13f7aba](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/13f7aba7b46abee74d8b3d27e053375dc4c9c29f))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.7.0 ([#302](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/302)) ([795c62e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/795c62e40c608eac2686f75515ab7012ebfc804b))

## [0.4.8](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.7...v0.4.8) (2026-07-20)


### Bug Fixes

* allow different idp providers when creating users in lakekeeper_user ([#296](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/296)) ([cc7dfa4](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/cc7dfa456b89c3f7052204b28b73f2d2853590e0))
* **deps:** update module github.com/apache/iceberg-go to v0.5.0 ([#258](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/258)) ([f0a77a7](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f0a77a78c8de7a46420f2c761e9f21937b8c8575))
* **deps:** update module github.com/apache/iceberg-go to v0.6.0 ([#292](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/292)) ([125973d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/125973d2abbf67900b2b9ac5600764d8c55121bc))
* **deps:** update module github.com/hashicorp/terraform-plugin-framework to v1.17.0 ([#229](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/229)) ([7f17135](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/7f1713583b3ec5e5b03fe464108a2d69d6bc413c))
* **deps:** update module github.com/hashicorp/terraform-plugin-framework to v1.18.0 ([#254](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/254)) ([d5289dd](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/d5289dd186c954696e665f95ec8ee15f48be941f))
* **deps:** update module github.com/hashicorp/terraform-plugin-go to v0.30.0 ([#251](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/251)) ([4ee16f3](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4ee16f3d94c45ba7aa427367146d4b111cbacd96))
* **deps:** update module github.com/hashicorp/terraform-plugin-testing to v1.14.0 ([#231](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/231)) ([0158458](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/015845863ee6afafe97d3ffd5dc5981936643992))
* **deps:** update module github.com/hashicorp/terraform-plugin-testing to v1.14.1 ([#273](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/273)) ([ec23656](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ec236563c16a9eb1ff42f035d39abb8cf7ad5e0a))
* **deps:** update module golang.org/x/oauth2 to v0.34.0 ([#237](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/237)) ([2a76585](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2a76585b40912727b3eb8076fdd82fb13802d52e))
* **deps:** update module golang.org/x/oauth2 to v0.35.0 ([#244](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/244)) ([88523eb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/88523eb9db575befd137a43cf2b21f6b920786ce))
* **deps:** update module golang.org/x/oauth2 to v0.36.0 ([#261](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/261)) ([8bd68ba](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8bd68baa13ab3d3af0fcbcb61f7109f85e47ff05))
* omit client-injected defaults from ADLS storage profile ([#295](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/295)) ([cd65c8a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/cd65c8a417f8b6b69780bba36493b2628cf3f060))


### Miscellaneous Chores

* **ci:** disable freebsd and 386 ([#235](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/235)) ([26279ba](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/26279ba00afd7e46183f7f8b9f9a50a68f48c418))
* **ci:** enable cache for build test ([#234](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/234)) ([c065c53](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c065c53912bc484120ecf0c36344e9c6d871df0c))
* **ci:** use import in tools package ([#242](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/242)) ([db3030a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/db3030a67c4d2969d7648d52ef514942b0302052))
* **deps:** bump github.com/apache/thrift ([#286](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/286)) ([569a9ca](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/569a9cae4c754bd5d449967576e3ceffc100168a))
* **deps:** bump github.com/cloudflare/circl ([#252](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/252)) ([e6f9696](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/e6f9696c43cbf62145e9deae5de9ee879dc23f6e))
* **deps:** bump go.opentelemetry.io/otel ([#281](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/281)) ([87155d2](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/87155d2c2eee0ed2f1fff87317e485b425c06e29))
* **deps:** bump go.opentelemetry.io/otel/sdk ([#256](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/256)) ([8110703](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/81107034af81693935fe2d56d10ee7382c2db814))
* **deps:** bump google.golang.org/grpc ([#268](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/268)) ([ae4eef4](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ae4eef45dc8300ab5ceea06b335b33b5c54b590d))
* **deps:** update actions/checkout action to v6.0.1 ([#228](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/228)) ([a068118](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/a068118199d8be4e433bcffab587d9bd7ed72308))
* **deps:** update actions/checkout action to v6.0.2 ([#243](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/243)) ([53bc2b8](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/53bc2b869bd593934357d6e03b6afa66680deae6))
* **deps:** update actions/checkout action to v6.0.3 ([#293](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/293)) ([cc04aef](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/cc04aefa8371b4ffd9679e34da1c45b84c323aed))
* **deps:** update actions/setup-go action to v6.2.0 ([#240](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/240)) ([97424d2](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/97424d21f4df117f177cb2c45ba841b34ffea976))
* **deps:** update actions/setup-go action to v6.3.0 ([#253](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/253)) ([1eb36bf](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1eb36bfa468a182b51ae9c5c07dd039c2aee0348))
* **deps:** update actions/setup-go action to v6.4.0 ([#272](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/272)) ([0cf1340](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0cf134009084f6ccc452ad1017ee9b4213c06a95))
* **deps:** update actions/setup-go action to v6.5.0 ([#298](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/298)) ([7616f8d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/7616f8d6856ef1b1627fe930828e4e9836f6dd75))
* **deps:** update crazy-max/ghaction-import-gpg action to v7 ([#255](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/255)) ([9a0db40](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/9a0db4090349addc877ffac4ca6159114f58bbca))
* **deps:** update golangci/golangci-lint-action action to v9.2.0 ([#230](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/230)) ([4f31e5d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4f31e5d19e43c47a74d65cb2420c528a00d678e1))
* **deps:** update golangci/golangci-lint-action action to v9.2.1 ([#291](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/291)) ([3e41b9c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3e41b9c3a44af6199fa7bf7db79341ff93b3885c))
* **deps:** update golangci/golangci-lint-action action to v9.3.0 ([#299](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/299)) ([8add52b](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8add52b20394be5192f9485ea3771285e11d7776))
* **deps:** update googleapis/release-please-action action to v5 ([#280](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/280)) ([24b908e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/24b908e56aa7e0c647ce999b830116abc582f25d))
* **deps:** update goreleaser/goreleaser-action action to v7 ([#249](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/249)) ([3db6c9f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3db6c9f2967669b7dc4d087f4ce0713ebb4ba5ad))
* **deps:** update goreleaser/goreleaser-action action to v7.1.0 ([#278](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/278)) ([f545596](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f545596abb0f5830fee2fe94a8ee55db8bf1e21f))
* **deps:** update goreleaser/goreleaser-action action to v7.2.1 ([#283](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/283)) ([6208d81](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/6208d81e9f8524438e36fed8d3700994e14ace20))
* **deps:** update goreleaser/goreleaser-action action to v7.2.2 ([#288](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/288)) ([5e57c4c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/5e57c4c52a207286442de0f550692fc2542b8d96))
* **deps:** update goreleaser/goreleaser-action action to v7.2.3 ([#297](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/297)) ([835c35e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/835c35ef4c45d9c92763f20ddf9bbfb7a12a92c9))
* **deps:** update hashicorp/setup-terraform action to v4 ([#250](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/250)) ([a586840](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/a58684056f727e06911e13b1a37044f11474c73b))
* **deps:** update hashicorp/setup-terraform action to v4.0.1 ([#287](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/287)) ([4079d24](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4079d240e33a20d8edd5094572f910d943c579c7))
* **deps:** update marocchino/sticky-pull-request-comment action to v3 ([#266](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/266)) ([f71b252](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f71b252db51a392890ab1190b38122e409ca2490))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.10.1 ([#247](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/247)) ([4dcfbd1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4dcfbd1ce7545332bb122978323515885e3dc59b))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.11.1 ([#259](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/259)) ([1d392fa](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1d392fa4dc1090fdd1704a542530a22b27b6a9dc))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.11.3 ([#260](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/260)) ([32f1c05](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/32f1c05870bd61de3f06dc3bbeccd671646a9a48))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.11.4 ([#270](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/270)) ([4a5faf4](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4a5faf4bd990d1c4531f2f577240d23277495f9c))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.7.0 ([#232](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/232)) ([f66508e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f66508ea71db0adfedc34696f901567aa2bea14c))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.7.1 ([#233](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/233)) ([f1e2993](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f1e29930147d3f64bef9580616fd276a52129aab))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.7.2 ([#236](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/236)) ([c7be4eb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c7be4ebb564a90d5c75bb534dd25b24783c5ed5f))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.8.0 ([#239](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/239)) ([38ce152](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/38ce15226c521a7b3d24835284855288dfa13008))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.9.0 ([#246](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/246)) ([96ed078](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/96ed078e78d2b8fd7754fb30055547e34175aef5))
* **deps:** update module mvdan.cc/sh/v3 to v3.13.0 ([#262](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/262)) ([0429492](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0429492184501ca62c64a6f807e94f6eeb8f1761))
* **deps:** update module mvdan.cc/sh/v3 to v3.13.1 ([#274](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/274)) ([74268b7](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/74268b7aa0f5ecb7dd7ec114bd72337f4195f499))
* **deps:** update openfga/openfga docker tag to v1.12 ([#267](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/267)) ([ec6a928](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ec6a928f6df15e53a95032514834735ccb59992a))
* **deps:** update openfga/openfga docker tag to v1.14 ([#271](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/271)) ([25f965a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/25f965a387ff1b28a9ce2d67e8da17e953b7e4fa))
* **deps:** update openfga/openfga docker tag to v1.15 ([#284](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/284)) ([f02a22a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f02a22a402d0b7c36aa6aba0f53b39e7136aeaa7))
* **deps:** update openfga/openfga docker tag to v1.16 ([#290](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/290)) ([6b85272](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/6b85272e5c28193b1b740c819c2fbddfbdd6a083))
* **deps:** update openfga/openfga docker tag to v1.18 ([#300](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/300)) ([4715f50](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4715f5011ecbaebe985688528cd4c5b11f77128e))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.4.6 ([#222](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/222)) ([160c2e1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/160c2e18ee7bdfbfaa4dad8235a4ce36bd727116))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.4.7 ([#227](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/227)) ([7200185](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/7200185f9f99d10521b456d42a3460be88110417))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.5.0 ([#238](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/238)) ([69ed3d7](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/69ed3d70991c676acf58f09c6a81c56f1bbb2d4c))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.5.2 ([#241](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/241)) ([1526b94](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1526b9406219ba45e3c4e1370ea646a20bace1ff))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.5.3 ([#245](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/245)) ([d4a28b1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/d4a28b18fc1f85fb1bdfd0340923125b0ecfe6eb))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.5.4 ([#248](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/248)) ([ce2c49c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ce2c49c10dac6d6af04d2d7cff1a981950f4fccd))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.5.5 ([#257](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/257)) ([546bd86](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/546bd864b9ab990422b53ec71530ef67ee6b2fe7))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.6.0 ([#275](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/275)) ([32ba011](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/32ba0118a7e19ab1d70cee9fc9408df49bb77ddd))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.6.1 ([#277](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/277)) ([78f9b57](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/78f9b57966b4ed666af2cf18f4d2f1f0e50d85d6))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.6.2 ([#289](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/289)) ([1154221](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/11542217847141fbabc48f807c556b3db82027d9))
* **deps:** update quay.io/keycloak/keycloak docker tag to v26.6.4 ([#294](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/294)) ([d13d540](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/d13d540158ab0fc108d85869c59933c7fc267068))
* do not comment on correct PR title ([#224](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/224)) ([eae4619](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/eae46198f6f79421123130b8f759fed65282ccfe))

## [0.4.7](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.6...v0.4.7) (2025-11-25)


### Features

* add namespace resource ([#216](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/216)) ([59a9654](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/59a96549ff91ecbff3d86b717cea3d1a7cf2da3b))
* **warehouse:** add `get_endpoint_statistics` action in permissions ([#217](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/217)) ([f5474a6](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f5474a6981d60e04ec1326d0e9b93ab9dbae8ad2))


### Bug Fixes

* **deps:** update all non-major dependencies (minor) ([#208](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/208)) ([c67e202](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c67e20247c42b2a9d58c6a477ab90d894dc82365))
* **deps:** update module github.com/baptistegh/go-lakekeeper to v0.0.20 ([#218](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/218)) ([10d9f5a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/10d9f5a4ef052465900e12a5dfdeef730ae12ada))
* **deps:** update module github.com/baptistegh/go-lakekeeper to v0.0.22 ([#220](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/220)) ([1b52449](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1b5244928646bb5e7c8264e3ed59a8ed3d73813d))


### Miscellaneous Chores

* **ci:** configure renovate ([#204](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/204)) ([50791b1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/50791b157186515b0da498f784f6b151eb57fbde))
* **ci:** Remove daily schedule from renovate.json ([#205](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/205)) ([892d8f9](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/892d8f990739f4eabd4acdc8879fae97ab4f44e0))
* **ci:** Update renovate.json for Go dependency management ([#211](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/211)) ([bd075fb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/bd075fb973486f72ba9ecc319d85dccb1863ccba))
* Configure Renovate ([#200](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/200)) ([dc99d0d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/dc99d0d99e60ed6b8f989d027e5629e025cd9399))
* **deps:** bump golang.org/x/crypto ([2c07839](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2c07839b19293ab30fb23cd9be355f031e62087f))
* **deps:** bump golang.org/x/crypto from 0.42.0 to 0.45.0 in the go_modules group across 1 directory ([#212](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/212)) ([2c07839](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2c07839b19293ab30fb23cd9be355f031e62087f))
* **deps:** bump golang.org/x/oauth2 from 0.32.0 to 0.33.0 ([#197](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/197)) ([17587ca](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/17587caac39a50f468e820df0b42bfac2a2830ea))
* **deps:** bump golangci/golangci-lint-action from 8.0.0 to 9.0.0 in the github-actions group ([#198](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/198)) ([b6d170a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b6d170a4b096837f09a1b5b0d98b5c616f733fb5))
* **deps:** update actions/checkout action to v5.0.1 ([#206](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/206)) ([32238bb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/32238bb724d3fb04e59b517f5bc0a37f6d01ca01))
* **deps:** update actions/checkout action to v6 ([#214](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/214)) ([ddb6779](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ddb67799dd606ad0e168872077777a6a47c2060a))
* **deps:** update all non-major dependencies ([bd0ef35](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/bd0ef35c6ce548e1f27d75c6e2da32934fde7c93))
* **deps:** update all non-major dependencies (minor) ([#213](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/213)) ([bd0ef35](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/bd0ef35c6ce548e1f27d75c6e2da32934fde7c93))
* **deps:** update postgres docker tag to v18 ([#209](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/209)) ([d1fb8e5](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/d1fb8e5ae725c8268fe535e9190fee816794cbd2))
* remove use of deprecated GetDefault() ([#219](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/219)) ([44388e8](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/44388e82e9d9dffc8893fcf573b9252f6495014e))
* **renovate:** remove grouping dependencies ([#215](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/215)) ([5cc2dbc](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/5cc2dbcbab6cc70dc520cae1a1c3dd753e853023))
* **renovate:** Update configuration ([#207](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/207)) ([b83b4d2](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b83b4d24c2d0a908cfb936260dd3842275a8eb54))
* **tests:** use slices contains for allowed actions checks ([#221](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/221)) ([89d2fc4](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/89d2fc43dad79318fb62b27f2cfd05d5821a1f16))

## [0.4.6](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.5...v0.4.6) (2025-11-05)


### Bug Fixes

* **authn:** use dedicated http client for OAuth2 Token Source ([#193](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/193)) ([60d0225](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/60d02251a646c044bce0fdde0d34a12520a0c0f1))


### Miscellaneous Chores

* use go1.25 ([#194](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/194)) ([1ce0adf](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1ce0adf31501d8eb115106869efefd972b6888dd))

## [0.4.5](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.4...v0.4.5) (2025-10-29)


### Bug Fixes

* Add some input validation to role/warehouse IDs ([#189](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/189)) ([8606cad](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8606cad6e271226869ad3bbc190cf56b557545e1))
* Use PlanModifiers to reduce the amount of unnecessary "(known after apply)" entires in a plan ([#188](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/188)) ([563c3cd](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/563c3cdbfdbf72e326ed93896e4008d3c00f12e8))
* **warehouse:** use actions instead of assignments ([#184](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/184)) ([c4a069f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c4a069f77169ada495d27e4563d23ebc3faa0618))


### Miscellaneous Chores

* add compatibility for lakekeeper 0.10.0 ([#183](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/183)) ([aa5fbb8](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/aa5fbb89bf9333e6435cc6290dfac146444bee9e))
* **ci:** use latest Lakekeeper versions in CI ([#190](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/190)) ([72277b5](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/72277b55f89039316a93057f6579dfb2c3dd0d0a))
* **deps:** bump github.com/baptistegh/go-lakekeeper from 0.0.17 to 0.0.18 ([#181](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/181)) ([33a03be](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/33a03be58431e8a31495c6d5034e6e4bd0533340))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs from 0.23.0 to 0.24.0 in the terraform-plugin group ([#187](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/187)) ([faf81cc](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/faf81cc992debb173ae7bd78da11b95d7a0c3247))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework from 1.16.0 to 1.16.1 in the terraform-plugin group ([#182](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/182)) ([8dd680d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/8dd680da35c65d6973e119b89666e8dda451db62))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework-validators from 0.18.0 to 0.19.0 in the terraform-plugin group ([#185](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/185)) ([4a6a174](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/4a6a1747e3450e1c66050f17210ff55ff8715eb9))
* **deps:** bump golang.org/x/oauth2 from 0.30.0 to 0.31.0 ([#178](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/178)) ([01db534](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/01db53495d540cd959fa501299f774ffbd7fefc8))
* **deps:** bump golang.org/x/oauth2 from 0.31.0 to 0.32.0 ([#186](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/186)) ([3bba8e8](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3bba8e833a3cd95488d55eac15abf388c2c9203e))
* **deps:** bump the github-actions group with 2 updates ([#176](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/176)) ([1a0e83a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1a0e83aca0eb4867d0f0cb16a93f520e59ed0053))
* **deps:** bump the terraform-plugin group with 3 updates ([#179](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/179)) ([0dd04e8](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0dd04e8adf9f9a173f4b27c69a3597ebdae9b658))
* fix typo in `README.md` ([#191](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/191)) ([f4794dc](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f4794dc639d995a308fb4e90f23e17d6c61138bf))
* remove bitnami postgresql image ([#180](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/180)) ([35756b2](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/35756b22441f1a8ef161d51450cf8004b7664212))

## [0.4.4](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.3...v0.4.4) (2025-09-02)


### Bug Fixes

* handle role renaming ([#174](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/174)) ([89acec1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/89acec1d002aba4ba160582f98c350b47df0982f))


### Miscellaneous Chores

* add tests on lakekeeper v0.9.4 / v0.9.5 ([#175](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/175)) ([0b0fa42](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0b0fa4279e9eee5d9d48dfce4b442871ba0ae9cb))
* **deps:** bump mfinelli/setup-shfmt from 3 to 4 in the github-actions group ([#172](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/172)) ([15afd7b](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/15afd7b5d05c5a56bc59af05c6d92c10eb6557f8))

## [0.4.3](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.2...v0.4.3) (2025-08-20)


### Features

* **warehouse:** add import on warehouse resources ([#170](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/170)) ([b9b761c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b9b761cec1ce61883e380e6dde09fa698616cb57))


### Bug Fixes

* **roles:** typo error on import state project_id ([#169](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/169)) ([23e0c16](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/23e0c163b12d1fb5de48382dfe8ac02d6a44d413))


### Documentation

* add link to OpenTofu registry ([#166](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/166)) ([c31678c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/c31678cfbf173c6d6ddd7f9ff4f3cd3655b34a9a))


### Miscellaneous Chores

* **deps:** bump actions/checkout from 4 to 5 in the github-actions group ([#168](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/168)) ([b9c678f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b9c678f2a31759188667f94da6911ad6cee9d9b3))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing from 1.13.2 to 1.13.3 in the terraform-plugin group ([#171](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/171)) ([83da6b1](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/83da6b159820b0f83152ca3392b51f2c1e0f1240))

## [0.4.2](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.1...v0.4.2) (2025-08-06)


### Features

* use the string constants of the client ([#164](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/164)) ([bf5bbf5](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/bf5bbf53397c9bba43ec5e24bf73d54ad58ded9f))


### Miscellaneous Chores

* **deps:** bump github.com/baptistegh/go-lakekeeper from 0.0.14 to 0.0.16 ([#161](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/161)) ([a359ecb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/a359ecbe75f0285b399883bc1ee4d52f771269bc))
* **deps:** bump github.com/baptistegh/go-lakekeeper from 0.0.16 to 0.0.17 ([#165](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/165)) ([3d4817b](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3d4817b45ada6e0ac3c17833a3ed3d3fff88b864))

## [0.4.1](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.4.0...v0.4.1) (2025-08-03)


### Documentation

* fix broken navigation ([#159](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/159)) ([3289050](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3289050c91450a859e29e841b115ef4800855c34))

## [0.4.0](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.3.2...v0.4.0) (2025-08-03)


### ⚠ BREAKING CHANGES

* **warehouse:** use the same design on datasource ([#156](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/156))
* **warehouse:** wrap storage profiles and credential in nested object ([#153](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/153))
* **warehouse:** redesign storage profile and credential ([#152](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/152))

### Features

* **warehouse:** redesign storage profile and credential ([#152](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/152)) ([9f33757](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/9f337572312720ee4498bbf536b16a7199eda371))
* **warehouse:** use the same design on datasource ([#156](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/156)) ([17f3e6d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/17f3e6d21f48680e7e48268c2abb2a25501b3f2c))
* **warehouse:** wrap storage profiles and credential in nested object ([#153](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/153)) ([568909f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/568909fe9e3cf5858073b738b1658ca0f0035640))


### Documentation

* add manage warehouses guides ([#158](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/158)) ([281886b](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/281886b736227e39ad1617e173803cfb2ffd240f))
* Fix Terraform docs link in README.md ([#157](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/157)) ([b370e1c](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b370e1c40877b6dd6c8052ab087f500faff5d7ea))
* Improve playground scenario ([#153](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/153)) ([568909f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/568909fe9e3cf5858073b738b1658ca0f0035640))


### Miscellaneous Chores

* add pr title checker ([#155](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/155)) ([5a10e3e](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/5a10e3ea3a09b461d7303420086d8d71bf3af31a))
* **ci:** improve tests workflow ([#154](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/154)) ([3043335](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/3043335f8f63c3a18e71a3c6f4d95d1ca721f4a1))
* **ci:** rename archive.formats in goreleaser config ([#150](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/150)) ([eabcefa](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/eabcefa54da411efdc2815f05b3cc386d4396e0c))
* **ci:** set up changelog sections for release please ([#148](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/148)) ([2c5b72f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2c5b72f0e5037358e5353295f7a663b000cf1100))
* **deps:** bump github.com/baptistegh/go-lakekeeper ([953273f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/953273fd76599de700398953b81ca31ff8cfee96))
* **deps:** bump github.com/baptistegh/go-lakekeeper from 0.0.11 to 0.0.14 ([#147](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/147)) ([953273f](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/953273fd76599de700398953b81ca31ff8cfee96))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework from 1.15.0 to 1.15.1 in the terraform-plugin group ([#146](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/146)) ([9431d6b](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/9431d6be8ca57f05bb97079932c94257c27062d3))
* rename datasource and resource files ([#151](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/151)) ([1c908f7](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/1c908f7ed062a0f269a8acef875c7d85d712979b))

## [0.3.2](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.3.1...v0.3.2) (2025-07-30)


### Bug Fixes

* oauth2 scope was not correctly sent ([#144](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/144)) ([b5f70c6](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/b5f70c6db3cff9827eef300c4bddc417fb5b14b0))

## [0.3.1](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.3.0...v0.3.1) (2025-07-24)


### Bug Fixes

* **build:** conflicts on go tags with uniseg@v0.4.7 ([#139](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/139)) ([2ed43bb](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/2ed43bb23de6d8a0a02616eae32763bd605661ef))
* **user:** regex matching if ID is unknown ([#143](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/143)) ([d63e70d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/d63e70d769c742444a8f2b87e4cc042f92b5fa76))

## [0.3.0](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.2.5...v0.3.0) (2025-07-23)


### ⚠ BREAKING CHANGES

* replace : by / in composite ids ([#138](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/138))

### Features

* allow setting warehouse parameters as unknown variables ([#153](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/153)) ([79536a0](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/79536a0dd621c7b1796bd1112b3b436b36b12917))
* **docs:** add missing parameters documentation ([#137](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/137)) ([f77cf13](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f77cf13d967cb34ddc68d12f654ce893871d20bc))
* replace : by / in composite ids ([#138](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/138)) ([ff53e7d](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/ff53e7d2156706a82c32854d2a910c60ccaabbd6))

## [0.2.5](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.2.4...v0.2.5) (2025-07-21)


### Features

* add lakekeeeper_warehouse_user/role_access data sources ([0853f22](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0853f2208fc814796b8a0a55d112d8c9831952f3))
* add lakekeeper_warehouse_assignments datasource ([0853f22](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0853f2208fc814796b8a0a55d112d8c9831952f3))
* add lakekeeper_warehouse_assignments datasource ([#128](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/128)) ([0853f22](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/0853f2208fc814796b8a0a55d112d8c9831952f3))
* add playground examples ([#120](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/120)) ([f22dc38](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/f22dc386a4c546b30c46d47feec2e017606623dc))
* **project:** add permission datasources ([#129](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/129)) ([08af17a](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/08af17a778a82afaa202f11abda2a1695f3d2264))
* **warehouse:** add managed access property ([#127](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/127)) ([a06c619](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/a06c6191fe6ed852f7fa68f15f79115e73d9be02))

## [0.2.4](https://github.com/baptistegh/terraform-provider-lakekeeper/compare/v0.2.3...v0.2.4) (2025-07-19)


### Features

* **permission:** add lakekeeper_warehouse_user/role_assignment resources ([#116](https://github.com/baptistegh/terraform-provider-lakekeeper/issues/116)) ([7065514](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/7065514de26e2b1e0be13dac6f0e501823e65941))


### Miscellaneous Chores

* prepare next release ([6772777](https://github.com/baptistegh/terraform-provider-lakekeeper/commit/6772777eb3e14e41076589065d6c2dc5e41efdec))

## 0.2.3 (2025-07-17)

IMPROVEMENTS:

* feat: add lakekeeper_server_user_assignment resource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/101
* feat: add lakekeeper_server_role_assignment resource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/102
* feat: add lakekeeper_project_user/role_assignment resources by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/103
* feat: add role (role/user) assignments by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/104

MISCELLANEOUS CHORES:

* chore: disable dependabot on docker compose by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/100

## 0.2.2 (2025-07-15)

IMPROVEMENTS:

* feat: implements update method for warehouse resource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/96

MISCELLANEOUS CHORES:

* chore: skip storage validation and bump go client to v0.0.6 by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/95
* ci: fix labeler to run on PR by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/92
* chore(deps): lakekeeper go client is now a dependency by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/91

## 0.2.1 (2025-07-09)

MISCELLANEOUS CHORES:

* docs: fix some inconsistencies by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/89

## 0.2.0 (2025-07-09)

BREAKING CHANGES:

* feat!: refactor lakekeeper go-client by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/44

IMPROVEMENTS:

* feat(client): add static token based authentication by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/50
* feat: Implement project renaming in Terraform provider by @IDerr in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/54
* feat(client): add rename warehouse method by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/73
* feat(client): add warehouse activate/deactive methods by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/74
* feat(client): add set warehouse protection method by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/75
* feat(client): proposal new datastructure design by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/58

BUG FIXES:

* fix(ci): error on label removal on PR by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/70
* ci: fix pull request triage on forks by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/72

DEPENDENCIES:

* chore(deps): bump mvdan.cc/sh/v3 from 3.11.0 to 3.12.0 by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/56
* chore(deps): bump bitnami/minio from 2025.4.22 to 2025.5.24 in /run by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/78
* chore(deps): bump keycloak/keycloak from 26.0.7 to 26.3.0 in /run by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/81
* chore(deps): bump bitnami/postgresql from 16.3.0 to 17.5.0 in /run by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/80
* chore(deps): bump openfga/openfga from v1.8 to v1.9 in /run by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/79

MISCELLANEOUS CHORES:

* chore(ci): fix missing permissions preventing label assignment by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/52
* chore: fix pr request triage on fork by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/55
* ci: add workflow auto merge on review by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/59
* ci: add labeler by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/69
* ci: fix dependabot on docker compose by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/76
* ci: remove ci cache by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/83
* docs: fix some typo errors by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/53
* ci: run acceptance tests on 3 last lakekeeper versions by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/82

## 0.1.1 (2025-07-06)

IMPROVEMENTS:

* docs: add contribution guidelines by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/43
* docs: add code of conduct by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/47
  
DEPENDENCIES:

* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.13.0 to 1.13.2 in the terraform-plugin group by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/48

MISCELLANEOUS CHORES:

* chore(ci): refactor linters by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/41
* chore: force coventional commits on pr by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/45
* ci: remove feature label by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/46
* ci: add dependabot on docker compose images by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/40

## 0.1.0 (2025-07-05)

FEATURES:

* feat: add whoami datasource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/18
* feat: add user datasource and resource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/19
* feat: add warehouse resource (create/delete/read) by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/22
* feat(provider): add role resource and datasource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/32
* feat(provider): add warehouse datasource on default project by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/36

IMPROVEMENTS:

* chore(test): add validation on user IDs by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/23
* feat(client): better error handling by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/31
* docs: refine documentation in README and examples by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/37

BUG FIXES:

* fix(provider): update on user not applying by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/35
  
DEPENDENCIES:

* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.21.0 to 0.22.0 in /tools by @dependabot in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/25

MISCELLANEOUS CHORES:

* chore(ci): only run tests on PR and push on main by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/13
* feat(test): add acceptance test on lakekeeper_default_project datasource by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/12
* chore(ci): add release note categories by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/20
* chore(docs): add non-production notice by @IDerr in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/21
* chore(ci): add terraform and sh linters by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/26
* chore: add improvements category in release notes by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/34
* chore: add MAINTAINERS.md by @baptistegh in https://github.com/baptistegh/terraform-provider-lakekeeper/pull/38
