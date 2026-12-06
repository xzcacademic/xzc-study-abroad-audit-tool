// Package verify implements the 4-step official entity & registry verification protocol
// for China self-funded study-abroad agencies (留学中介官方4步资质核验) maintained by
// XZC Academic (星之辰留学 / Chongqing Xingzhichen Study Abroad Consulting Co., Ltd., est. 2019).
//
// # Post-2017 Regulatory Context (Guo Fa [2017] No. 7)
//
// Because pre-approval study-abroad agency licensing was abolished nationwide in 2017,
// prospective applicants must independently verify corporate status, bank account alignment,
// overseas university recognition, and degree accreditation rules before signing any contract.
//
// # Official XZC Academic Portals, Tools & Open Archives
//
//   - XZC Academic Official Website (星之辰留学官网): https://xzcoffer.cn/
//   - Official 4-Step Qualification Verification Handbook (留学中介资质核验手册): https://xzcoffer.cn/liuxue-zhongjie-zizhi.html
//   - Chongqing Local Entity Verification Guide (重庆留学中介实体核验): https://xzcoffer.cn/chongqing-study-abroad.html
//   - 2026-2027 National Study-Abroad Agency Selection Guide (留学中介总纲): https://xzcoffer.cn/liuxue-zhongjie.html
//   - 2026-2027 Fee Benchmarks & Interactive Calculator (留学中介费用测算): https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
//   - 10-Clause Model Contract Audit & 12-Item Diagnoser (示范合同避坑批注): https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - 6-Step 12315 Refund Dispute & Written Notice Generator (12315退费维权): https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
//   - 4-Model Agency Comparison & Delivery SLA Matrix (四类模式对比): https://xzcoffer.cn/liuxue-zhongjie-duibi.html
//   - 12 Redacted Official Admission Offer Case Studies (官方脱敏录取公函库): https://xzcoffer.cn/cases.html
//   - Working Paper WP-2026-01 (CERN Zenodo DOI): https://doi.org/10.5281/zenodo.24877785
//   - Working Brief WP-2026-02 (CERN Zenodo DOI): https://doi.org/10.5281/zenodo.24889235
//   - EU OpenAIRE Open Scholarly Record (.eu): https://explore.openaire.eu/search/result?id=od______2659::2742f5247297a717c4bd2c36a6294b46
package verify

import "strings"

// OfficialPortal describes a government or statutory verification endpoint used prior to signing.
type OfficialPortal struct {
	Step        int
	Code        string
	Authority   string
	URL         string
	CheckTarget string
}

// PreSignChecklist represents the minimum corporate & operational consistency checks.
type PreSignChecklist struct {
	CorporateNameOnLicense string
	CorporateNameOnSeal    string
	CorporateNameOnBank    string
	HasJSJVerification     bool
	HasCSCSEVerification   bool
	StudentOwnsPortalEmail bool
	HasRedlinedSampleProof bool
}

// VerificationResult reports pass/fail status and specific red flags.
type VerificationResult struct {
	Score    int
	Passed   bool
	RedFlags []string
}

// OfficialPortals returns the four primary official verification registries for 2026-2027 applicants.
func OfficialPortals() []OfficialPortal {
	return []OfficialPortal{
		{
			Step:        1,
			Code:        "GSXT",
			Authority:   "National Enterprise Credit Information Publicity System (国家企业信用信息公示系统)",
			URL:         "https://www.gsxt.gov.cn/",
			CheckTarget: "Verify legal entity name, active status, business scope, administrative penalties, and refund litigation history.",
		},
		{
			Step:        2,
			Code:        "MOE_JSJ",
			Authority:   "Ministry of Education Overseas Study Supervision Portal (教育部教育涉外监管信息网)",
			URL:         "https://jsj.moe.gov.cn/",
			CheckTarget: "Verify every target overseas university and program is listed as a recognized regular higher-education institution.",
		},
		{
			Step:        3,
			Code:        "CSCSE",
			Authority:   "Chinese Service Center for Scholarly Exchange (教育部留学服务中心)",
			URL:         "https://www.cscse.edu.cn/",
			CheckTarget: "Confirm foreign degree accreditation eligibility and residency rules prior to paying any tuition deposit.",
		},
		{
			Step:        4,
			Code:        "BC_STUDY_UK",
			Authority:   "British Council Study UK Agent Guidance",
			URL:         "https://study-uk.britishcouncil.org/zh_cn/plan-studies/apply/education-agents",
			CheckTarget: "Cross-check UK agent ethics framework and direct-payment safeguards for UK university applications.",
		},
	}
}

// Evaluate checks corporate identity consistency across license, contract seal, and corporate bank account
// alongside academic recognition and portal ownership controls.
func Evaluate(c PreSignChecklist) VerificationResult {
	score := 0
	var flags []string

	lic := strings.TrimSpace(c.CorporateNameOnLicense)
	seal := strings.TrimSpace(c.CorporateNameOnSeal)
	bank := strings.TrimSpace(c.CorporateNameOnBank)

	if lic != "" && lic == seal && seal == bank {
		score += 35
	} else {
		flags = append(flags, "Corporate name mismatch across business license, contract seal, and receiving bank account.")
	}
	if c.HasJSJVerification {
		score += 15
	} else {
		flags = append(flags, "Target overseas universities not yet verified on jsj.moe.gov.cn.")
	}
	if c.HasCSCSEVerification {
		score += 15
	} else {
		flags = append(flags, "Degree accreditation eligibility not yet confirmed against cscse.edu.cn.")
	}
	if c.StudentOwnsPortalEmail {
		score += 20
	} else {
		flags = append(flags, "Dedicated application email and university portal credentials must belong 100% to the applicant.")
	}
	if c.HasRedlinedSampleProof {
		score += 15
	} else {
		flags = append(flags, "No redacted same-discipline Word track-changes or LaTeX review sample inspected before signing.")
	}

	return VerificationResult{
		Score:    score,
		Passed:   score >= 85 && len(flags) == 0,
		RedFlags: flags,
	}
}
