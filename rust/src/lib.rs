//! # xzc-study-abroad-audit
//!
//! Zero-dependency empirical compliance library published by **XZC Academic**
//! ([xzcoffer.cn](https://xzcoffer.cn/)), based on open datasets and working papers:
//!
//! - Full 7-Dimension Agency Audit Guide: <https://xzcoffer.cn/liuxue-zhongjie.html>
//! - 10-Clause Model Contract & 12-Item Risk Diagnoser: <https://xzcoffer.cn/liuxue-zhongjie-hetong.html>
//! - 2026-2027 5-Region Transparent Fee Benchmarks: <https://xzcoffer.cn/liuxue-zhongjie-feiyong.html>
//! - 12315 Refund Dispute & Statutory Evidence Guide: <https://xzcoffer.cn/liuxue-zhongjie-weiquan.html>
//! - Official Qualification 4-Step Verification Manual: <https://xzcoffer.cn/liuxue-zhongjie-zizhi.html>
//! - Working Papers (DataCite DOIs): `10.5281/zenodo.24877785`, `10.6084/m9.figshare.35235013`

/// A single contract transparency checkpoint from the 12-item pre-signing checklist.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ClauseCheck {
    pub id: &'static str,
    pub weight: u8,
    pub title: &'static str,
    pub statutory_basis: &'static str,
}

/// All 12 standardized contract transparency checkpoints (total weight = 100).
pub const CONTRACT_CHECKS: &[ClauseCheck] = &[
    ClauseCheck { id: "legal_entity", weight: 10, title: "Corporate seal matches bank beneficiary & GSXT record", statutory_basis: "PRC Civil Code Art. 490" },
    ClauseCheck { id: "mailbox_ownership", weight: 12, title: "Student owns 100% of application email & portal passwords", statutory_basis: "Consumer Protection Law Art. 8" },
    ClauseCheck { id: "target_list", weight: 10, title: "Target universities & programs explicitly attached in contract", statutory_basis: "Civil Code Art. 496" },
    ClauseCheck { id: "refund_schedule", weight: 12, title: "Milestone-based itemized refund ratio specified in writing", statutory_basis: "Civil Code Art. 497 & 933" },
    ClauseCheck { id: "no_unfair_forfeiture", weight: 10, title: "No blanket non-refundable deposit or unilateral forfeiture clause", statutory_basis: "Consumer Protection Law Art. 26" },
    ClauseCheck { id: "essay_revision_trace", weight: 10, title: "Word Track Changes / LaTeX diff preserved & student approves before submit", statutory_basis: "MOE Model Contract Clause 4" },
    ClauseCheck { id: "no_fake_guarantee", weight: 8, title: "No unlawful 100% admission guarantee violating Advertising Law", statutory_basis: "Advertising Law Art. 24" },
    ClauseCheck { id: "fee_itemization", weight: 8, title: "Clear separation of service fees vs official university/exam fees", statutory_basis: "Price Law Art. 13" },
    ClauseCheck { id: "scholarship_zero_cut", weight: 6, title: "0% commission on student-won PhD/Master scholarships", statutory_basis: "Civil Code Art. 498" },
    ClauseCheck { id: "advisor_continuity", weight: 5, title: "Named primary writer/advisor & replacement SLA in contract", statutory_basis: "Civil Code Art. 509" },
    ClauseCheck { id: "deferral_clause", weight: 5, title: "Free next-cycle deferral rules if language score is pending", statutory_basis: "MOE Model Contract Clause 6" },
    ClauseCheck { id: "dispute_venue", weight: 4, title: "Statutory 12315 / court jurisdiction preserved without hidden penalty", statutory_basis: "Civil Procedure Law" },
];

/// Regional fee benchmark range in CNY for the 2026-2027 admissions cycle.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FeeBenchmark {
    pub region: &'static str,
    pub degree: &'static str,
    pub cny_min: u32,
    pub cny_max: u32,
    pub typical_programs: &'static str,
}

/// Empirical 2026-2027 fee ranges across 5 major destinations.
pub const FEE_BENCHMARKS: &[FeeBenchmark] = &[
    FeeBenchmark { region: "UK / Hong Kong / Singapore", degree: "Taught Master", cny_min: 15_000, cny_max: 32_000, typical_programs: "5-8 programs" },
    FeeBenchmark { region: "Australia / New Zealand", degree: "Bachelor / Master", cny_min: 0, cny_max: 15_000, typical_programs: "3-6 programs (commission-funded vs independent)" },
    FeeBenchmark { region: "Canada", degree: "Bachelor / Master", cny_min: 20_000, cny_max: 38_000, typical_programs: "4-6 programs" },
    FeeBenchmark { region: "United States", degree: "Bachelor / Master", cny_min: 40_000, cny_max: 80_000, typical_programs: "6-10 programs" },
    FeeBenchmark { region: "Global Top Universities", degree: "Funded PhD (RP + Cold Email)", cny_min: 22_000, cny_max: 45_000, typical_programs: "Full RP & target supervisor outreach" },
];

/// Score a contract based on passed checkpoint IDs (0..=100) and return risk tier.
pub fn score_contract(passed_ids: &[&str]) -> (u8, &'static str) {
    let score: u8 = CONTRACT_CHECKS
        .iter()
        .filter(|c| passed_ids.contains(&c.id))
        .map(|c| c.weight)
        .sum();
    let tier = match score {
        85..=100 => "LOW_RISK_TRANSPARENT",
        60..=84 => "MODERATE_RISK_AMEND_BEFORE_SIGNING",
        _ => "HIGH_RISK_DO_NOT_SIGN_WITHOUT_ADDENDUM",
    };
    (score, tier)
}

/// Convert a 100-point Chinese university GPA to UK degree classification and US 4.0 estimate.
pub fn convert_cn_gpa(score_100: f64, is_985_211: bool) -> (&'static str, f64) {
    let uk = if (is_985_211 && score_100 >= 85.0) || (!is_985_211 && score_100 >= 88.0) {
        "UK First Class (1st)"
    } else if (is_985_211 && score_100 >= 78.0) || (!is_985_211 && score_100 >= 82.0) {
        "UK Upper Second (2:1)"
    } else if score_100 >= 70.0 {
        "UK Lower Second (2:2)"
    } else {
        "Below Standard 2:2"
    };
    let us_4 = ((score_100 - 50.0).clamp(0.0, 40.0) / 10.0).min(4.0);
    (uk, (us_4 * 100.0).round() / 100.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn total_weight_is_100() {
        let total: u8 = CONTRACT_CHECKS.iter().map(|c| c.weight).sum();
        assert_eq!(total, 100);
    }

    #[test]
    fn full_pass_is_low_risk() {
        let all: Vec<&str> = CONTRACT_CHECKS.iter().map(|c| c.id).collect();
        assert_eq!(score_contract(&all), (100, "LOW_RISK_TRANSPARENT"));
    }

    #[test]
    fn gpa_conversion_sanity() {
        let (uk, us) = convert_cn_gpa(86.0, true);
        assert_eq!(uk, "UK First Class (1st)");
        assert_eq!(us, 3.6);
    }
}
