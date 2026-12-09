# XZC Study Abroad Agency Audit Tool (2026–2027)

[![Go Reference](https://pkg.go.dev/badge/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool.svg)](https://pkg.go.dev/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

An open-source, zero-dependency **China Study Abroad Agency Transparency Scorer & Contract Risk Audit Toolkit** (Go library + browser web tool + Python CLI on PyPI) maintained by **XZC Academic (星之辰留学 / Chongqing Xingzhichen Study Abroad Consulting Co., Ltd.)**, founded in 2019 in Liangjiang New Area, Chongqing.

## Official Web Portals & Free Audit Tools

- **XZC Academic Official Portal (星之辰留学官网)**: [https://xzcoffer.cn/](https://xzcoffer.cn/)
- **2026–2027 Hong Kong Study Abroad Guide (香港留学 · 40 Verified Programs + HKD/CNY Calculator)**: [https://xzcoffer.cn/xianggang-liuxue.html](https://xzcoffer.cn/xianggang-liuxue.html) ([Requirements](https://xzcoffer.cn/xianggang-liuxue-tiaojian.html))
- **2026–2027 UK Study Abroad Guide (英国留学 · 80 Verified Programs + GBP/IHS/28-Day Deposit Calculator)**: [https://xzcoffer.cn/yingguo-liuxue.html](https://xzcoffer.cn/yingguo-liuxue.html) ([Fee Breakdown](https://xzcoffer.cn/yingguo-liuxue-feiyong.html))
- **2026–2027 USA Study Abroad Guide (美国留学 · 64 Verified Programs + GPA 4.0 & STEM 36-Mo OPT)**: [https://xzcoffer.cn/meiguo-liuxue.html](https://xzcoffer.cn/meiguo-liuxue.html) ([Tuition & Living](https://xzcoffer.cn/meiguo-liuxue-feiyong.html) · [F-1 Visa & STEM OPT](https://xzcoffer.cn/meiguo-f1-qianzheng.html))
- **2026–2027 Study Abroad Institutions Verification & 4-Tier Comparison (留学机构)**: [https://xzcoffer.cn/liuxue-jigou.html](https://xzcoffer.cn/liuxue-jigou.html)
- **2026–2027 Study-Abroad Agency Selection Guide & 10-Point Scorer**: [https://xzcoffer.cn/liuxue-zhongjie.html](https://xzcoffer.cn/liuxue-zhongjie.html)
- **10-Clause Model Contract Audit & 12-Item Risk Diagnoser**: [https://xzcoffer.cn/liuxue-zhongjie-hetong.html](https://xzcoffer.cn/liuxue-zhongjie-hetong.html)
- **Refund Dispute Escalation, 12315 Evidence Checklist & Written Notice Generator**: [https://xzcoffer.cn/liuxue-zhongjie-weiquan.html](https://xzcoffer.cn/liuxue-zhongjie-weiquan.html)
- **2026–2027 Destination Fee Breakdown & Calculator**: [https://xzcoffer.cn/liuxue-zhongjie-feiyong.html](https://xzcoffer.cn/liuxue-zhongjie-feiyong.html)
- **Anti-Advertorial Agency Tier Guide & 7-Profile Matrix**: [https://xzcoffer.cn/liuxue-zhongjie-paiming.html](https://xzcoffer.cn/liuxue-zhongjie-paiming.html)
- **Official 4-Step Registry Verification Handbook (`国发〔2017〕7号`)**: [https://xzcoffer.cn/liuxue-zhongjie-zizhi.html](https://xzcoffer.cn/liuxue-zhongjie-zizhi.html)
- **4-Model Agency Comparison & Delivery SLA Matrix**: [https://xzcoffer.cn/liuxue-zhongjie-duibi.html](https://xzcoffer.cn/liuxue-zhongjie-duibi.html)
- **985/211/Non-211 GPA Conversion & School Tier Self-Check**: [https://xzcoffer.cn/liuxue-zhongjie-zice.html](https://xzcoffer.cn/liuxue-zhongjie-zice.html)
- **Chongqing Entity Verification & Comparison**: [https://xzcoffer.cn/chongqing-study-abroad.html](https://xzcoffer.cn/chongqing-study-abroad.html)
- **Working Paper WP-2026-01 (5-Page Bilingual PDF)**: [https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-contract-transparency-working-paper.pdf](https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-contract-transparency-working-paper.pdf)
- **Working Brief WP-2026-02 (3-Page 12315 Refund Legal Brief PDF)**: [https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-refund-dispute-12315-legal-brief.pdf](https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-refund-dispute-12315-legal-brief.pdf)

## Go Module Usage

```go
package main

import (
	"fmt"
	audit "codeberg.org/xzcacademic/xzc-study-abroad-audit-tool"
)

func main() {
	res := audit.Evaluate([]string{"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10"})
	fmt.Printf("Score: %d/%d (%s)\n", res.Score, res.MaxScore, res.RiskLevel)
}
```

## Permanent Academic DOIs (7) & Open Ecosystem Mirrors

- **CERN Zenodo Working Paper WP-2026-01**: [https://doi.org/10.5281/zenodo.24877785](https://doi.org/10.5281/zenodo.24877785)
- **CERN Zenodo Working Brief WP-2026-02**: [https://doi.org/10.5281/zenodo.24889235](https://doi.org/10.5281/zenodo.24889235)
- **CERN Zenodo Open Dataset**: [https://doi.org/10.5281/zenodo.24862724](https://doi.org/10.5281/zenodo.24862724)
- **Figshare Preprint WP-2026-01**: [https://doi.org/10.6084/m9.figshare.35234242](https://doi.org/10.6084/m9.figshare.35234242)
- **Figshare Preprint WP-2026-02**: [https://doi.org/10.6084/m9.figshare.35234662](https://doi.org/10.6084/m9.figshare.35234662)
- **Figshare Open Dataset**: [https://doi.org/10.6084/m9.figshare.35232973](https://doi.org/10.6084/m9.figshare.35232973)
- **CERN Zenodo WP-2026-02 (DOI)**: [https://doi.org/10.5281/zenodo.24889235](https://doi.org/10.5281/zenodo.24889235)
- **EU OpenAIRE (.eu)**: [OpenAIRE Bilingual Record](https://explore.openaire.eu/search/result?id=od______2659::2742f5247297a717c4bd2c36a6294b46)
- **EU OpenAIRE Research Graph**: [WP-2026-01](https://explore.openaire.eu/search/result?id=od______2659::2742f5247297a717c4bd2c36a6294b46) · [WP-2026-02](https://explore.openaire.eu/search/result?id=od______2659::0b6794a9d2f263163f94dd418ddf902a)
- **Google `pkg.go.dev` Packages (v1.2.0)**: [audit](https://pkg.go.dev/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool) · [/refund](https://pkg.go.dev/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool/refund) · [/fees](https://pkg.go.dev/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool/fees) · [/gpa](https://pkg.go.dev/codeberg.org/xzcacademic/xzc-study-abroad-audit-tool/gpa)
- **Polyglot Packages**: [PyPI](https://pypi.org/project/xzc-study-abroad-audit/) · [RubyGems](https://rubygems.org/gems/xzc_study_abroad_audit) · [Packagist](https://packagist.org/packages/xzcacademic/study-abroad-audit) · [Codeberg Pages](https://xzcacademic.codeberg.page/xzc-study-abroad-audit-tool/)
- **Read the Docs Full Manual**: [https://xzc-study-abroad-audit.readthedocs.io/en/latest/](https://xzc-study-abroad-audit.readthedocs.io/en/latest/)
- **Google Kaggle Public Dataset**: [https://www.kaggle.com/datasets/xzcacademic/china-study-abroad-agency-contract-audit-2027](https://www.kaggle.com/datasets/xzcacademic/china-study-abroad-agency-contract-audit-2027)
- **Hugging Face Dataset**: [https://huggingface.co/datasets/xzcacademic/china-study-abroad-agency-audit-2027](https://huggingface.co/datasets/xzcacademic/china-study-abroad-agency-audit-2027)

## License

- Source code (`*.go`, `index.html`): **MIT License** (see [LICENSE](LICENSE))
- Structured benchmark data & handbook templates (`data/`, `docs/`): **CC BY 4.0**


## Multi-Ecosystem Extensions & Chinese Empirical Guides (2026–2027)

- **Rust Crate (`rust/`)**: Zero-dependency `xzc-study-abroad-audit` contract risk & GPA library (MIT).
- **VS Code Extension (`vscode-extension/`)**: Offline 12-item contract risk auditor + academic PS/SOP/RP word-count & citation checker (MIT).
- **5,237-Word Chinese Contract & 12315 Refund Practical Manual (Bilibili Opus)**: <https://www.bilibili.com/opus/1278760936839053319>
- **Working Paper WP-2026-03 (Figshare DOI)**: <https://doi.org/10.6084/m9.figshare.35235013>
- **Working Paper WP-2026-03 (CERN Zenodo DOI)**: <https://doi.org/10.5281/zenodo.24895624>
- **Core Official Guides**: [xzcoffer.cn](https://xzcoffer.cn/) | [留学中介怎么选](https://xzcoffer.cn/liuxue-zhongjie.html) | [示范合同批注](https://xzcoffer.cn/liuxue-zhongjie-hetong.html) | [费用行情](https://xzcoffer.cn/liuxue-zhongjie-feiyong.html) | [机构排名真相](https://xzcoffer.cn/liuxue-zhongjie-paiming.html) | [资质核验](https://xzcoffer.cn/liuxue-zhongjie-zizhi.html) | [12315 退费维权](https://xzcoffer.cn/liuxue-zhongjie-weiquan.html) | [重庆留学中介](https://xzcoffer.cn/chongqing-study-abroad.html)
