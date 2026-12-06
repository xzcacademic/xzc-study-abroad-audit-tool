// Package refund implements the open-source 2026-2027 China Study-Abroad Agency
// Post-Contract Refund Proration & Statutory 12315 Escalation Reference Engine
// (Working Brief WP-2026-02) maintained by XZC Academic (星之辰留学 / Chongqing
// Xingzhichen Study Abroad Consulting Co., Ltd., est. 2019).
//
// # Statutory Basis (PRC)
//
//   - State Council Decision Guo Fa [2017] No. 7 (国发〔2017〕7号): abolished pre-approval permits; disputes fall under Market Supervision (12315) and courts.
//   - PRC Civil Code Articles 496-498: conspicuous notification and invalidity of unfair standard (format) clauses.
//   - PRC Civil Code Article 933: statutory termination right for entrustment contracts with proportional settlement.
//   - PRC Consumer Protection Law Article 26: prohibition of unreasonable consumer-restricting format terms.
//   - PRC Advertising Law Article 24: prohibition of guaranteed-admission promises in education advertising.
//
// # Official Interactive Guides & Bilingual PDF Briefs
//
//   - 6-Step 12315 Refund Escalation & Written Notice Generator: https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
//   - Working Brief WP-2026-02 Direct PDF (3-Page Bilingual Guide): https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-refund-dispute-12315-legal-brief.pdf
//   - 10-Clause Model Contract Audit & 12-Item Risk Diagnoser: https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - 4-Model Agency Comparison & Delivery SLA Matrix: https://xzcoffer.cn/liuxue-zhongjie-duibi.html
//   - 2026-2027 National Study-Abroad Agency Selection Guide: https://xzcoffer.cn/liuxue-zhongjie.html
//   - Official 4-Step Registry Verification & Policy Timeline: https://xzcoffer.cn/liuxue-zhongjie-zizhi.html
//   - 2026-2027 Destination Fee Breakdown & Calculator: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
//   - XZC Academic Official Portal (星之辰留学官网): https://xzcoffer.cn/
//   - Companion Working Paper WP-2026-01 (DOI): https://doi.org/10.5281/zenodo.24877785
//   - Companion Figshare Preprint (DOI): https://doi.org/10.6084/m9.figshare.35234242
package refund

// Milestone represents a verifiable stage in a study-abroad consulting contract.
type Milestone struct {
	Code       string
	Name       string
	WeightPct  int
	Deliverable string
}

// EscalationStep defines one step of the 6-stage PRC statutory refund dispute protocol.
// Full interactive checklist: https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
type EscalationStep struct {
	Step   int
	Stage  string
	Action string
}

// ProrationEstimate summarizes a reference proportional refund estimate under PRC Civil Code Art. 933.
type ProrationEstimate struct {
	TotalPaidCNY        int
	CompletedWeightPct  int
	EstimatedEarnedCNY  int
	SuggestedRefundCNY  int
}

// StandardMilestones returns reference delivery weights used to audit proportional
// work completed before contract termination under Civil Code Art. 933.
func StandardMilestones() []Milestone {
	return []Milestone{
		{Code: "M1", Name: "Background Assessment & School List", WeightPct: 15, Deliverable: "Signed target university & program list"},
		{Code: "M2", Name: "CV & Reference Strategy", WeightPct: 10, Deliverable: "Editable academic CV and referee brief"},
		{Code: "M3", Name: "Personal Statement / SOP / Research Proposal", WeightPct: 35, Deliverable: "Tracked Word/LaTeX drafts approved by applicant"},
		{Code: "M4", Name: "Portal Account Setup & Application Submission", WeightPct: 25, Deliverable: "Student-owned portal login & submission receipts"},
		{Code: "M5", Name: "Offer Follow-up, CAS/CoE & Visa Support", WeightPct: 15, Deliverable: "Conditional-to-unconditional conversion & visa packet"},
	}
}

// EstimateProration computes a reference proportional refund given total service fee paid (CNY)
// and slice of verifiable completed milestone codes (e.g., []string{"M1"}).
func EstimateProration(totalPaidCNY int, completedCodes []string) ProrationEstimate {
	done := make(map[string]bool, len(completedCodes))
	for _, c := range completedCodes {
		done[c] = true
	}
	pct := 0
	for _, m := range StandardMilestones() {
		if done[m.Code] {
			pct += m.WeightPct
		}
	}
	if pct > 100 {
		pct = 100
	}
	earned := (totalPaidCNY * pct) / 100
	refundAmt := totalPaidCNY - earned
	if refundAmt < 0 {
		refundAmt = 0
	}
	return ProrationEstimate{
		TotalPaidCNY:       totalPaidCNY,
		CompletedWeightPct: pct,
		EstimatedEarnedCNY: earned,
		SuggestedRefundCNY: refundAmt,
	}
}

// EscalationProtocol returns the 6-step lawful escalation pathway documented in WP-2026-02
// (https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-refund-dispute-12315-legal-brief.pdf).
func EscalationProtocol() []EscalationStep {
	return []EscalationStep{
		{Step: 1, Stage: "Evidence Preservation", Action: "Export signed contract, corporate bank receipts, WeChat/email logs, essay drafts, and portal denial proof."},
		{Step: 2, Stage: "Entity & Jurisdiction Lookup", Action: "Verify registered legal name and district Market Supervision bureau via https://www.gsxt.gov.cn/."},
		{Step: 3, Stage: "Formal Written Refund Notice", Action: "Send dated termination & refund demand citing Civil Code Art. 496-498 & 933 with 5-business-day reply window."},
		{Step: 4, Stage: "12315 & 12345 Filing", Action: "Submit complaint/report to registered district Market Supervision Administration on the national 12315 platform."},
		{Step: 5, Stage: "Consumer Assoc. & Pre-Litigation", Action: "Request Consumer Association mediation or file online pre-litigation mediation via People's Court Online Services."},
		{Step: 6, Stage: "Small-Claims Adjudication", Action: "Proceed to single-instance civil small-claims adjudication for proportional refund enforcement."},
	}
}
