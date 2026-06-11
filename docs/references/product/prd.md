# .hub — Member Check-In System

## Product Requirements Document · v0.1.0

**Status:** Draft  
**Last updated:** April 16, 2026  
**Location:** Tbilisi, Georgia

---

## 1. Problem Statement

.hub currently has no digital system for tracking members or managing coworking subscriptions. Member information is scattered across Telegram group chats, direct messages, and informal notes. There is no single source of truth for who has an active subscription, when it starts or ends, or how often members visit.

This creates friction for staff. Verifying a member’s status requires manual lookup across multiple channels, and there is no reliable historical record of subscriptions, visits, or check-in activity. As a result, staff lose time during day-to-day operations and the owner has no structured data to understand occupancy patterns or member retention over time.

---

## 2. Goals

- Give staff a single place to manage members and subscriptions, replacing informal Telegram-based tracking
- Give members a frictionless self-service check-in experience in the browser
- Support both self check-in and staff-assisted check-in with minimal interruption to guests
- Accumulate structured data on subscriptions, check-ins, and check-in attempts as a foundation for future operational decisions

### Non-goals

- No payment processing in `v0.1.0`; payments are handled offline
- No integration with Chaduna POS in `v0.1.0`
- No native mobile app in `v0.1.0`
- No automated reminders, emails, or push notifications in `v0.1.0`
- No advanced analytics or reporting in `v0.1.0` beyond basic operational dashboard information and per-member history
- No multi-location support in `v0.1.0`

---

## 3. Success Indicators

The system is considered successful if the following are true:

- Most recorded check-ins complete in under 2 seconds
- Staff use the dashboard as the primary source for membership status verification
- The system captures a growing record of member visits, subscriptions, and check-in attempts
- Self-check-in becomes a meaningful share of recorded member check-ins over time

---

## 4. User Personas

### Owner

The .hub owner. Needs confidence that staff are using the system correctly and that data is being captured reliably. Wants visibility into active members and operational health. In `v0.1.0`, has all admin capabilities plus staff access management.

### Staff / Admin

A .hub or Chaduna café staff member on duty. Their primary job is not .hub management, so the system must be fast, simple, and require little to no training. Key tasks: verify member status, check members in, activate or renew subscriptions, correct mistakes, and handle exceptions.

### Member

A freelancer, remote worker, digital nomad, or developer using .hub as a workspace. Likely tech-comfortable. Wants minimal friction: sign in with Google once, view subscription status clearly, and check in without unnecessary interaction with staff.

---

## 5. Roles and Permissions

### Member

Can:

- Sign in with Google
- View own profile
- View own subscription status
- View own QR code
- Self-check in
- View own visit history

### Staff / Admin

Can:

- Search members
- View member profiles
- Check members in manually
- Scan QR codes
- Assign subscriptions
- Renew subscriptions
- Assign pending subscriptions
- Correct operational records
- Reverse mistaken check-ins
- Edit or cancel subscriptions with audit trail

### Owner

Can do everything Staff / Admin can do, plus:

- Manage staff access
- Deactivate member accounts

---

## 6. Operational Rules

### Location and Time

- The system operates in the `Asia/Tbilisi` timezone
- Check-ins are limited to once per calendar day
- Calendar-day rules are based on Tbilisi local time

### Onboarding

- Onboarding is member-first
- Members must sign in with Google before they exist in the system
- Staff cannot pre-create provisional member records before Google sign-in
- Existing offline members are onboarded by staff sharing a link to the web app and asking members to sign in with Google

### Authentication

- Google sign-in only
- No email/password authentication
- Google sign-in is not restricted to approved email domains

### Subscription Activation

- Subscription activation is performed by Staff / Admin or Owner
- Admins select the subscription tier and start date
- The system calculates the end date automatically
- Start dates may be set in the past, present, or future
- A future subscription becomes `pending` until its start date

### Subscription Duration Rules

- `half-day`: valid on the selected start date only
- `daily`: valid on the selected start date only
- `weekly`: valid for 7 calendar days starting from the selected start date
- `monthly`: valid for 30 calendar days starting from the selected start date

### Subscription Behavior

- All subscription tiers grant full-day access in `v0.1.0`
- `half-day` and `daily` are recorded distinctly, even though both grant full-day access in MVP
- No checkout logic is planned in v0.1.0
- A member may have at most one active subscription and one pending subscription at a time
- Pending subscriptions remain unchanged even if the current subscription is modified
- Staff / Admin can assign a pending subscription directly – those are basically subscriptions that start in the future

### Statuses

The system supports these operational statuses:

- `active`
- `pending`
- `expired`
- `no subscription`
- `checked in today`

### Check-In Rules

- A successful check-in is recorded once per member per calendar day
- Duplicate check-in attempts do not create additional visits
- Duplicate attempts are suppressed as visits but may still be recorded as attempts
- Members with `active` subscriptions may self-check in
- Members with `pending`, `expired`, or `no subscription` status cannot self-check in automatically
- Staff may manually check in a member even if the subscription is expired or missing
- Manual overrides are logged

### Corrections and Audit

- Only Staff / Admin and Owner can correct operational records
- All corrections are logged
- Check-ins can be reversed
- Subscriptions can be edited or canceled with audit trail
- Audit history should include who made the change and when

### Visit Counting

- `visits this period` means successful check-ins recorded during the currently active subscription window only
- Pending subscriptions are ignored for this count until they become active
- If the active subscription is corrected, the visit count updates against the corrected subscription window

### Historical Record Retention

The system is intended to preserve a full historical record of member activity, not just recent operational data.

The database should retain:

- member records
- subscription records
- successful check-ins
- check-in timestamps
- reversed check-ins
- check-in attempts
- audit log entries for operational actions and corrections

Dashboard views may emphasize current or recent information, but the underlying historical data should remain available in the database for future reference and reporting.

---

## 7. User Stories

### Member

- As a member, I want to sign in with my Google account so I do not have to manage a separate password
- As a member, I want to see my subscription status, tier, and expiry date so I know whether I can check in
- As a member, I want a visible `Check in` button in my dashboard so I can check in quickly without involving staff
- As a member, I want a personal QR code I can show if needed so staff can check me in quickly
- As a member, I want confirmation that my check-in succeeded so I know I am registered for the day
- As a member, I want to view my visit history so I can see my past usage

### Staff / Admin

- As a staff member, I want to verify a member’s status from any device so I can handle entry quickly
- As a staff member, I want to see when a member has already self-checked in so I do not need to interrupt them
- As a staff member, I want to scan a member QR code so I can check them in quickly when needed
- As a staff member, I want to search for a member by name or email and check them in manually so I can handle cases where they do not have their phone
- As a staff member, I want to assign or renew subscriptions with a chosen start date so I can reflect real business operations accurately
- As a staff member, I want to assign a future subscription so renewals can be recorded in advance
- As a staff member, I want to correct mistaken check-ins or subscription records so operational errors can be fixed

### Owner

- As an owner, I want to see all members and their current subscription status in one dashboard so I have a clear operational view
- As an owner, I want subscription and check-in history to accumulate over time so future reporting is possible
- As an owner, I want to manage staff access so I can control who can operate the system
- As an owner, I want to deactivate member accounts if needed

---

## 8. Check-In Experience Priority

The intended check-in flow in `v0.1.0` is:

1. Primary: member taps `Check in` in their personal dashboard
2. Secondary: member shows QR code for staff scan
3. Fallback: staff searches for the member and checks them in manually

This prioritization is intentional. The member dashboard `Check in` button is a core requirement, not a secondary convenience. It is intended to reduce QR scanning and staff interruption, not merely supplement them.

---

## 9. Feature Overview

### 9.1 Member Accounts

Members sign in with Google. On first sign-in, a member account is created automatically.

Each member has a personal dashboard showing:

- name
- email
- subscription tier
- subscription status
- expiry date
- days remaining
- visible `Check in` button
- personal QR code
- visit history

### 9.2 Member Self Check-In

Every member dashboard includes a visible `Check in` button.

When tapped:

- the system checks whether the member has an active subscription
- the system checks whether the member has already checked in today
- if valid, a check-in is recorded instantly
- the member sees a clear success message
- staff can immediately see the updated checked-in status on their own dashboard/device

This is the preferred check-in path.

### 9.3 QR Identification and Assisted Check-In

Each member has a permanent QR code accessible from their dashboard. In `v0.1.0`, QR is not the primary check-in method. The primary check-in flow is member self-check-in from the personal dashboard.

The QR code exists primarily as a fast identity lookup and assisted staff workflow. It is useful when:

- a new member has signed in and staff needs to locate their account quickly to assign a subscription
- a member has an expired, pending, or missing subscription and staff needs to locate their record quickly
- a member cannot self-check in due to a device or browser issue
- staff needs a fast way to identify the correct member record in person

Staff can scan the QR code using a browser-based scanner page from the entrance tablet or any staff device.

The scanner should support the following outcomes:

- `active + not checked in today` -> success, check-in created
- `active + already checked in today` -> no new check-in, show already checked in
- `pending only` -> no automatic check-in, show pending subscription
- `expired / no subscription` -> no automatic check-in, show status and allow staff override/manual action
- duplicate attempt -> suppressed as visit, recorded as attempt


### 9.4 Manual Check-In

Staff can search for any member by name or email and manually check them in from the admin dashboard.

Manual check-in is used when:

- the member does not have their phone
- the member prefers staff assistance
- the member has an expired or missing subscription and staff chooses to allow entry
- a correction or override is needed

All manual overrides are logged.

### 9.5 Subscription Management

Staff / Admin and Owner can assign, renew, edit, or cancel subscriptions from a member profile.

Available tiers:

- half-day — `15 GEL`
- daily — `30 GEL`
- weekly — `100 GEL`
- monthly — `300 GEL`

The system must:

- allow admins to choose the subscription start date
- calculate the end date automatically
- allow future-dated subscriptions
- allow direct assignment of pending subscriptions
- preserve a pending subscription even if the active subscription is later modified
- record the subscription tier distinctly even when enforcement behavior is the same in MVP

### 9.6 Admin Dashboard

The admin dashboard is the primary operational interface for staff.

It shows:

- name
- email
- subscription tier
- status
- expiry date
- checked in today
- last visit date
- visits this period

It supports filters for:

- active / expired / all
- checked in today
- subscription tier
- visit recency

It supports actions for:

- view profile
- check in
- renew subscription

The dashboard should clearly reflect when a member has already self-checked in so staff do not need to interrupt them.

### 9.7 Member Profile for Staff

From the admin dashboard, staff can open a member profile to:

- view current subscription and status
- view pending subscription if one exists
- assign or renew subscriptions
- manually check in the member
- view visit history
- access correction tools
- view audit history relevant to that member

### 9.8 QR Scanner Page

A dedicated browser-based scanner page is designed to run full-screen on the .hub entrance tablet and also work from any staff device.

Requirements:

- browser-based
- camera-based
- no dedicated scanner hardware required
- fast enough for routine doorway use
- displays clear status/result messages

### 9.9 Correction Tools and Audit Trail

The system must track who:

- created a member
- assigned a subscription
- renewed a subscription
- edited a subscription
- canceled a subscription
- performed a manual check-in
- reversed a check-in
- deactivated a member account

All such actions must be logged with timestamp and actor.

Check-in attempts may be recorded for system history, but Staff / Admin do not need a separate UI for viewing attempts in `v0.1.0`.

---

## 10. Status and Message Guidance

The system should display clear, human-readable status messages in member and staff flows.

Examples:

- `Checked in successfully`
- `Already checked in today`
- `Your subscription has not started yet`
- `Your subscription is expired. Please approach a staff member to renew`
- `You do not have an active subscription. Please approach a staff member`
- `Manual staff approval required`

Exact copy can be refined during design, but status-specific messaging is required.

---

## 11. Design Principles

The product must align with the authentic visual identity and atmosphere of `.hub` rather than using a generic dashboard or default SaaS aesthetic.

Design should:

- reflect `.hub` as a real physical place with its own character
- feel intentional, warm, and modern
- avoid generic “AI app” styling and interchangeable admin-dashboard patterns
- prioritize speed and clarity for staff workflows
- make the member experience feel lightweight, welcoming, and low-friction

Detailed visual direction, brand references, and UI styling should be defined in a separate design document.


## 12. Constraints and Scope

- Browser-only in `v0.1.0`
- No native mobile app
- Google sign-in only
- No payment processing
- No POS integration
- No automated notifications
- No check-out flow in the system
- Single location only: `.hub`, Tbilisi
- Half-day subscriptions are recorded but not time-enforced in MVP
- Basic operational counters and member history are in scope; formal reporting is not

---

## 13. Out of Scope but Next Likely Steps

Potential future work after `v0.1.0`:

- expiry reminders
- basic reporting
- payment integration
- membership pause / freeze
- time-based enforcement for half-day subscriptions
- richer occupancy and retention analytics

---

## 14. Summary of MVP Intent

`v0.1.0` is an operational system for bringing .hub membership into a structured digital workflow.

Its purpose is to:

- systemize member records
- let members self-check in with minimal friction
- let staff verify and manage subscriptions quickly
- support real-world exceptions through controlled overrides
- build a reliable history of subscriptions and visits for future use
