// Package fees implements the open-source 2026-2027 China Study-Abroad Agency
// Transparent Fee Benchmark & Third-Party Official Cost Cashflow Model maintained by
// XZC Academic (星之辰留学 / Chongqing Xingzhichen Study Abroad Consulting Co., Ltd., est. 2019).
//
// # Benchmark Coverage (2026-2027 Application Cycle)
//
//   - UK Taught Master's (G5 / QS Top 100): transparent full-service and half-DIY tiers.
//   - Hong Kong & Singapore (HKU / CUHK / HKUST / NUS / NTU): multi-program fee caps.
//   - Australia (Go8) & Zero-Fee Commission Model: disclosing university rebate conflicts.
//   - United States Master's & Fully-Funded PhD: Research Proposal (RP) and faculty outreach tiers.
//   - Mandatory Separation of Third-Party Official Fees (university application fees, tuition deposits, IELTS/TOEFL, visa/IHS).
//
// # Official Interactive Guides, Calculators & Working Papers
//
//   - 2026-2027 Study-Abroad Agency Fee Breakdown & Interactive Calculator: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
//   - 4-Model Study-Abroad Agency Comparison & Delivery SLA Matrix: https://xzcoffer.cn/liuxue-zhongjie-duibi.html
//   - 2026-2027 Study-Abroad Agency Tier Guide & 7-Profile Matrix: https://xzcoffer.cn/liuxue-zhongjie-paiming.html
//   - 2026-2027 National Study-Abroad Agency Selection Guide: https://xzcoffer.cn/liuxue-zhongjie.html
//   - 10-Clause Model Contract Audit & 12-Item Risk Diagnoser: https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - 6-Step 12315 Refund Dispute & Written Notice Generator: https://xzcoffer.cn/liuxue-zhongjie-weiquan.html
//   - XZC Academic Official Portal (星之辰留学官网): https://xzcoffer.cn/
//   - Working Paper WP-2026-01 Direct PDF (5-Page Bilingual Empirical Report): https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-contract-transparency-working-paper.pdf
//   - Working Brief WP-2026-02 Direct PDF (3-Page 12315 Refund Legal Brief): https://xzcoffer.cn/downloads/2026-2027-china-study-abroad-refund-dispute-12315-legal-brief.pdf
//   - Companion CERN Zenodo Working Paper WP-2026-01 (DOI): https://doi.org/10.5281/zenodo.24877785
//   - Companion Figshare Preprint WP-2026-01 (DOI): https://doi.org/10.6084/m9.figshare.35234242
package fees

// DestinationBand represents reference 2026-2027 agency service fee ranges in CNY
// alongside typical third-party official fees paid directly to universities or exam boards.
type DestinationBand struct {
	Code               string
	Destination        string
	TypicalMinCNY      int
	TypicalMaxCNY      int
	OfficialAppFeeNote string
	CommissionRiskNote string
}

// BudgetBreakdown summarizes separated agency fee versus direct third-party official cashflow.
// Interactive calculator: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
type BudgetBreakdown struct {
	DestinationCode     string
	AgencyFeeCNY        int
	OfficialFeesEstCNY  int
	TuitionDepositCNY   int
	TotalOutOfPocketCNY int
	DirectPaymentRule   string
}

// DestinationBands returns reference 2026-2027 fee bands across major study-abroad destinations.
func DestinationBands() []DestinationBand {
	return []DestinationBand{
		{
			Code:               "UK_MSC",
			Destination:        "United Kingdom Taught Master's (G5 / Russell Group)",
			TypicalMinCNY:      15000,
			TypicalMaxCNY:      38000,
			OfficialAppFeeNote: "GBP 50-150 per G5/business program; GBP 2,000-4,000 tuition deposit paid directly to university",
			CommissionRiskNote: "G5 institutions do not pay agency commissions; verify zero-fee offers do not steer away from non-partner schools",
		},
		{
			Code:               "HK_SG_MSC",
			Destination:        "Hong Kong & Singapore Master's (HKU/CUHK/HKUST/NUS/NTU)",
			TypicalMinCNY:      18000,
			TypicalMaxCNY:      42000,
			OfficialAppFeeNote: "HKD 300-600 or SGD 50-150 per program; high non-refundable offer deposit (HKD 40,000-120,000) paid directly",
			CommissionRiskNote: "Stagger submission rounds to avoid overlapping 14-day deposit deadlines",
		},
		{
			Code:               "AU_GO8",
			Destination:        "Australia Group of Eight (Go8) Master's",
			TypicalMinCNY:      0,
			TypicalMaxCNY:      18000,
			OfficialAppFeeNote: "AUD 100-150 application fee (sometimes waived via authorized channels); OSHC & CoE deposit paid directly",
			CommissionRiskNote: "Zero-fee models rely on university tuition commission; require written disclosure of partner vs non-partner schools",
		},
		{
			Code:               "US_GRAD",
			Destination:        "United States Master's (Top 30 / Top 50 STEM & Business)",
			TypicalMinCNY:      35000,
			TypicalMaxCNY:      75000,
			OfficialAppFeeNote: "USD 85-150 per program + WES/GRE/TOEFL official score reporting paid by student credit card",
			CommissionRiskNote: "Audit essay writer qualifications and reject undisclosed offshore or template subcontracting",
		},
		{
			Code:               "GLOBAL_PHD",
			Destination:        "Fully-Funded PhD / MPhil (UK / HK / SG / US / EU)",
			TypicalMinCNY:      38000,
			TypicalMaxCNY:      88000,
			OfficialAppFeeNote: "Application fees vary by faculty; scholarship/CSC/HKPFS review requires original Research Proposal",
			CommissionRiskNote: "Require discipline-matched PhD mentor credentials and original RP drafting trace logs",
		},
	}
}

// EstimateBudget separates agency consulting fees from third-party official expenses so
// applicants can verify that zero university/visa fees are bundled into non-refundable agency retainers.
func EstimateBudget(destCode string, agencyFeeCNY, officialFeesEstCNY, tuitionDepositCNY int) BudgetBreakdown {
	if agencyFeeCNY < 0 {
		agencyFeeCNY = 0
	}
	if officialFeesEstCNY < 0 {
		officialFeesEstCNY = 0
	}
	if tuitionDepositCNY < 0 {
		tuitionDepositCNY = 0
	}
	return BudgetBreakdown{
		DestinationCode:     destCode,
		AgencyFeeCNY:        agencyFeeCNY,
		OfficialFeesEstCNY:  officialFeesEstCNY,
		TuitionDepositCNY:   tuitionDepositCNY,
		TotalOutOfPocketCNY: agencyFeeCNY + officialFeesEstCNY + tuitionDepositCNY,
		DirectPaymentRule:   "All official application fees, tuition deposits, language tests, and visa fees must be paid directly by the applicant to official portals.",
	}
}
