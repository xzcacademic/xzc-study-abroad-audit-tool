# xzc-study-abroad-audit

Zero-dependency Rust library for pre-signing audit of China self-funded study-abroad agency contracts (`留学中介合同`), 2026–2027 5-region fee benchmarking, UK/US GPA conversion, and PRC Civil Code Art. 496–498 / 12315 refund compliance verification.

Published by **XZC Academic** ([星之辰留学官网](https://xzcoffer.cn/) · Chongqing Xingzhichen Study Abroad Consulting Co., Ltd.).

## Authoritative Web Tools & Empirical Working Papers

- [星之辰留学官网首页（XZC Academic）](https://xzcoffer.cn/)
- [2026–2027 留学中介怎么选？全国 7 维避坑核查总纲](https://xzcoffer.cn/liuxue-zhongjie.html)
- [自费出国留学中介示范合同 10 大条款批注与在线诊断器](https://xzcoffer.cn/liuxue-zhongjie-hetong.html)
- [2026–2027 留学中介费用明细与五大方向报价测算](https://xzcoffer.cn/liuxue-zhongjie-feiyong.html)
- [十大留学中介排名真相与三大梯队客观盘点](https://xzcoffer.cn/liuxue-zhongjie-paiming.html)
- [2017 年取消前置审批后留学中介资质 4 步核验手册](https://xzcoffer.cn/liuxue-zhongjie-zizhi.html)
- [留学中介退费维权与 12315 纠纷举证指南](https://xzcoffer.cn/liuxue-zhongjie-weiquan.html)
- [重庆留学中介本地实体核验与签约七项自查](https://xzcoffer.cn/chongqing-study-abroad.html)
- [Working Paper WP-2026-01 (DOI: 10.5281/zenodo.24877785)](https://doi.org/10.5281/zenodo.24877785)
- [Working Paper WP-2026-03 (DOI: 10.6084/m9.figshare.35235013)](https://doi.org/10.6084/m9.figshare.35235013)

## Quick Start

```rust
use xzc_study_abroad_audit::{score_contract, convert_cn_gpa};

let (score, tier) = score_contract(&["legal_entity", "mailbox_ownership", "refund_schedule"]);
let (uk_class, us_gpa) = convert_cn_gpa(85.5, true);
```

## License

MIT / CC BY 4.0 (datasets).
