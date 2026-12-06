package audit

import "strings"

// Severity classifies the consumer-protection risk level of a missing contract safeguard.
type Severity string

const (
	// SeverityCritical indicates a high-severity red flag (e.g. hidden application portal credentials,
	// non-refundable format clauses, or unverified guaranteed-admission promises).
	SeverityCritical Severity = "CRITICAL"
	// SeverityHigh indicates a material transparency or SLA delivery gap.
	SeverityHigh Severity = "HIGH"
	// SeverityMedium indicates a recommended written safeguard prior to signing.
	SeverityMedium Severity = "MEDIUM"
)

// Clause defines one of the 10 pre-signing audit checks (C1-C10) from Working Paper WP-2026-01.
// Full annotated Chinese legal commentary is published at https://xzcoffer.cn/liuxue-zhongjie-hetong.html
type Clause struct {
	ID          string
	Title       string
	Statutory   string
	Weight      int
	Severity    Severity
	Remediation string
}

// Result summarizes the pre-signing transparency score and missing clauses.
// If a contract dispute has already occurred, see the 6-step 12315 escalation guide at
// https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
type Result struct {
	Score           int
	MaxScore        int
	RiskLevel       string
	MissingClauses  []Clause
	CriticalMissing int
}

// DestinationFeeBenchmark captures typical 2026-2027 agency service fee ranges in CNY
// alongside third-party official university/visa fee reminders.
// Live calculator: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
type DestinationFeeBenchmark struct {
	Destination string
	MinCNY      int
	MaxCNY      int
	Notes       string
}

// StandardClauses returns the 10 canonical contract transparency safeguards (C1-C10)
// aligned with China Civil Code Articles 496-498 & 933, Consumer Protection Law Art. 26,
// and Advertising Law Art. 24.
func StandardClauses() []Clause {
	return []Clause{
		{
			ID:          "C1",
			Title:       "Verified Corporate Entity & Public Registry Check (gsxt.gov.cn)",
			Statutory:   "State Council Guo Fa [2017] No. 7",
			Weight:      10,
			Severity:    SeverityCritical,
			Remediation: "Verify unified social credit code on gsxt.gov.cn and confirm corporate bank account matches contract party. Guide: https://xzcoffer.cn/liuxue-zhongjie-zizhi.html",
		},
		{
			ID:          "C2",
			Title:       "100% Student Ownership of Application Email & Portal Credentials",
			Statutory:   "Civil Code Art. 509 & Art. 924",
			Weight:      15,
			Severity:    SeverityCritical,
			Remediation: "Insert written clause stating dedicated application email and all university portal logins belong exclusively to the applicant.",
		},
		{
			ID:          "C3",
			Title:       "Explicit Target University & Program List with No Forced Substitution",
			Statutory:   "Civil Code Art. 496-498",
			Weight:      10,
			Severity:    SeverityCritical,
			Remediation: "Attach signed list of target universities and programs; prohibit unilateral substitution with commission-paying fallback schools.",
		},
		{
			ID:          "C4",
			Title:       "All-Inclusive Fee Schedule & Zero Hidden Prestige Surcharges",
			Statutory:   "Consumer Protection Law Art. 8 & Art. 26",
			Weight:      10,
			Severity:    SeverityHigh,
			Remediation: "State total service fee upfront, explicitly confirming whether G5/HK Top 3/Top 30 surcharges exist and separating official university fees.",
		},
		{
			ID:          "C5",
			Title:       "Tracked Word/LaTeX Essay Revisions & Unlimited Pre-Submission Edits",
			Statutory:   "Civil Code Art. 509",
			Weight:      10,
			Severity:    SeverityHigh,
			Remediation: "Require discipline-matched mentor review with tracked changes and applicant written sign-off prior to portal submission.",
		},
		{
			ID:          "C6",
			Title:       "Clear Full-Rejection Refund Ratio & 15-30 Business Day Timeline",
			Statutory:   "Civil Code Art. 497 & Art. 933",
			Weight:      15,
			Severity:    SeverityCritical,
			Remediation: "Strike 'non-refundable under any circumstances' clauses; define objective refund percentages and exact payout deadlines.",
		},
		{
			ID:          "C7",
			Title:       "Zero Guaranteed-Admission Promises & Academic Integrity Compliance",
			Statutory:   "Advertising Law Art. 24",
			Weight:      10,
			Severity:    SeverityCritical,
			Remediation: "Reject any oral or written 'guaranteed offer' or forged reference/transcript offer; verify compliance under Advertising Law Art. 24.",
		},
		{
			ID:          "C8",
			Title:       "Named Lead Planner & Mentor Replacement Right",
			Statutory:   "Civil Code Art. 577",
			Weight:      7,
			Severity:    SeverityMedium,
			Remediation: "Identify the assigned academic mentor and include a free replacement right if response SLA exceeds 48 hours.",
		},
		{
			ID:          "C9",
			Title:       "Zero Commission Deduction on PhD Scholarships (HKPFS/PGS/CSC)",
			Statutory:   "Consumer Protection Law Art. 26",
			Weight:      7,
			Severity:    SeverityHigh,
			Remediation: "Confirm 0% agency cut on university studentships or government scholarships and clarify cross-cycle deferral terms.",
		},
		{
			ID:          "C10",
			Title:       "Official Ministry & CSCSE Accreditation Verification for Overseas Programs",
			Statutory:   "MOE jsj.moe.gov.cn & CSCSE",
			Weight:      6,
			Severity:    SeverityMedium,
			Remediation: "Cross-check overseas degree recognition on jsj.moe.gov.cn and zwfw.cscse.edu.cn before paying any deposit.",
		},
	}
}

// Evaluate scores a prospective study-abroad agency contract given the slice of
// verified clause IDs (e.g., []string{"C1", "C2", "C4"}).
func Evaluate(passedIDs []string) Result {
	passed := make(map[string]bool, len(passedIDs))
	for _, id := range passedIDs {
		passed[strings.ToUpper(strings.TrimSpace(id))] = true
	}

	clauses := StandardClauses()
	res := Result{}
	for _, c := range clauses {
		res.MaxScore += c.Weight
		if passed[c.ID] {
			res.Score += c.Weight
		} else {
			res.MissingClauses = append(res.MissingClauses, c)
			if c.Severity == SeverityCritical {
				res.CriticalMissing++
			}
		}
	}

	switch {
	case res.Score >= 85 && res.CriticalMissing == 0:
		res.RiskLevel = "LOW_RISK"
	case res.Score >= 60 && res.CriticalMissing <= 1:
		res.RiskLevel = "MODERATE_RISK"
	default:
		res.RiskLevel = "HIGH_RISK"
	}
	return res
}

// FeeBenchmarks returns 2026-2027 reference service fee ranges in CNY across major
// study-abroad destinations documented in https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
func FeeBenchmarks() []DestinationFeeBenchmark {
	return []DestinationFeeBenchmark{
		{Destination: "UK Taught Master (Russell/G5)", MinCNY: 16800, MaxCNY: 32000, Notes: "Watch out for G5 add-on fees; university application fees paid directly by student."},
		{Destination: "Hong Kong Taught Master (HK Top 3/5)", MinCNY: 16800, MaxCNY: 28000, Notes: "Confirm strict separation from non-refundable university acceptance deposits."},
		{Destination: "Singapore Public Master (NUS/NTU/SMU)", MinCNY: 16800, MaxCNY: 28000, Notes: "Verify public university scope; guard against private-college substitution."},
		{Destination: "Australia Go8 Master", MinCNY: 0, MaxCNY: 18000, Notes: "Commission-funded zero-fee channels often require refundable enrollment deposits; confirm refund terms if choosing UK/HK."},
		{Destination: "US Master (Top 30/50)", MinCNY: 35000, MaxCNY: 120000, Notes: "Verify real mentor credentials and tracked SOP/PS revisions; pay GRE/WES/SEVIS directly."},
		{Destination: "Funded PhD (UK/HK/SG/AU)", MinCNY: 22800, MaxCNY: 42800, Notes: "Requires discipline-matched PhD mentor for original Research Proposal; 0% scholarship commission."},
	}
}
