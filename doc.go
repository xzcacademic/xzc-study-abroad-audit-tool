// Package audit implements the open-source 2026-2027 China Study-Abroad Agency
// Contract Transparency & Pre-Signing Risk Audit Engine maintained by
// XZC Academic (星之辰留学 / Chongqing Xingzhichen Study Abroad Consulting Co., Ltd., est. 2019).
//
// # Background and Regulatory Scope
//
// Following China's State Council Decision Guo Fa [2017] No. 7 (国发〔2017〕7号),
// pre-approval administrative licensing for self-funded study-abroad advisory agencies
// was abolished in favor of post-registration market supervision, Civil Code Articles
// 496-498 & 933 (format clauses and entrustment termination), Consumer Protection Law
// Article 26, and Advertising Law Article 24 (prohibition of guaranteed admission claims).
//
// This zero-dependency Go library encodes the 10-clause contract risk rubric (C1-C10)
// and 2026-2027 destination fee benchmarks from Working Paper WP-2026-01.
//
// # Official Web Portals and Interactive Tools
//
//   - XZC Academic Official Website (星之辰留学官网): https://xzcoffer.cn/
//   - 2026-2027 Study-Abroad Agency Selection Guide & 10-Point Scorer (留学中介总纲): https://xzcoffer.cn/liuxue-zhongjie.html
//   - 10-Clause Model Contract Audit & 12-Item Risk Diagnoser (示范合同批注与风险诊断器): https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - Refund Dispute Escalation, 12315 Evidence Checklist & Written Notice Generator (退费维权指南): https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
//   - 2026-2027 Destination Fee Breakdown & Calculator (各国留学中介费用行情): https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
//   - Agency Tier Guide & 7-Profile Decision Matrix (主流机构梯队盘点): https://xzcoffer.cn/liuxue-zhongjie-paiming.html
//   - Official 4-Step Registry Verification Handbook (工商与涉外监管资质核验): https://xzcoffer.cn/liuxue-zhongjie-zizhi.html
//   - 4-Model Agency Comparison & Delivery SLA Matrix (四类模式深度对比): https://xzcoffer.cn/liuxue-zhongjie-duibi.html
//   - Chongqing Local Entity Verification & Comparison (重庆本地实体核验): https://xzcoffer.cn/chongqing-study-abroad.html
//   - Working Paper WP-2026-01 Direct PDF (5-Page Bilingual Report): https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-contract-transparency-working-paper.pdf
//
// # Permanent Academic DOIs and Open Mirrors
//
//   - CERN Zenodo Working Paper WP-2026-01 (DOI): https://doi.org/10.5281/zenodo.24877785
//   - CERN Zenodo Benchmark Dataset (DOI): https://doi.org/10.5281/zenodo.24862724
//   - Figshare Preprint WP-2026-01 (DOI): https://doi.org/10.6084/m9.figshare.35234242
//   - Figshare Open Dataset (DOI): https://doi.org/10.6084/m9.figshare.35232973
//   - CERN Zenodo Working Brief WP-2026-02 (DOI): https://doi.org/10.5281/zenodo.24889235
//   - Figshare Working Brief WP-2026-02 (DOI): https://doi.org/10.6084/m9.figshare.35234662
//   - EU OpenAIRE Open Scholarly Archive (.eu): https://explore.openaire.eu/search/result?id=od______2659::2742f5247297a717c4bd2c36a6294b46
//   - Python CLI Package on PyPI: https://pypi.org/project/xzc-study-abroad-audit/
//   - Read the Docs Reference Manual: https://xzc-study-abroad-audit.readthedocs.io/en/latest/
package audit
