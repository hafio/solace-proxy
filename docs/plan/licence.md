# The licence of solace-proxy

Decided by the human on 2026-12-19 (H36, "switch to draft version, do your
best"): the project is published under the custom licence of section 3, not
under the Business Source License 1.1 (H26, replaced in this point). The
Licensor is Solace Professional Services (H35).

The text was written by the agent. No lawyer has read it. The human can
replace it with a text from legal at any time before the first release
(WO-21); section 4 lists what a lawyer should look at first.

## 1. Why not the Business Source License

The human wants: source visible, non-production use free, production use
only by agreement, and no date on which that ends.

Read on mariadb.com on 2026-12-19 (licence text and adoption FAQ):

- MariaDB allows a vendor to use the licence text and the name "Business
  Source License" only while the vendor keeps the "Covenants of Licensor".
- Those covenants are: name a Change License that is GPL 2.0 or later, or
  compatible with it; give an Additional Use Grant or write "None"; name a
  Change Date; and "Not to modify this License in any other way."
- The licence itself applies the Change License on the Change Date "or the
  fourth anniversary of the first publicly available distribution of a
  specific version", whichever is first.

So every version under that licence becomes open source after at most four
years, and a text with that part removed breaks the covenants: it may not
be called the Business Source License, may not use the SPDX id `BUSL-1.1`,
and has no permission to reuse MariaDB's wording (the last point is the
agent's reading). The standard licences without a time limit do not fit
either: the PolyForm Free Trial licence caps evaluation at 32 days, the
PolyForm Noncommercial and Strict licences do not clearly cover a company
testing internally, and the PolyForm Internal Use licence allows
production. That leaves a text of the project's own. Section 3 copies no
sentence of the Business Source License.

## 2. What it does

| Point | Business Source License 1.1, grant "None" | This licence |
|---|---|---|
| Read, copy, change, redistribute | Yes | Yes, for non-production use only |
| Non-production use | Yes | Yes |
| Production use | Only by separate agreement | Only by separate agreement |
| Change to an open-source licence | After at most four years per version | Never |
| Standard, known to legal teams | Yes (`BUSL-1.1`) | No: a custom text |

SPDX expression, used wherever a licence id is written (the `LICENSE`
header, the release notes; the image ships the licence text under
`/licenses`): `LicenseRef-solace-proxy-NonProduction-1.0`.

## 3. The text

WO-01 writes the block below to the file `LICENSE` at the root of the
repository, unchanged except that `<year>` is replaced by the year of the
first publication.

```
solace-proxy Non-Production License, version 1.0
SPDX-License-Identifier: LicenseRef-solace-proxy-NonProduction-1.0

Licensor:  Solace Professional Services
Software:  solace-proxy, in every version the Licensor publishes under
           this licence
Copyright (c) <year> Solace Professional Services

1. Definitions

"Software" means the work named above, in source or any other form.

"Non-Production Use" means use of the Software for development, testing,
evaluation, demonstration or training, in an environment that carries no
live business traffic and that no business operation relies on. An
environment that stands by to take over live business traffic, such as a
disaster-recovery site, is not such an environment.

"Production Use" means any use that is not Non-Production Use.

"You" (also written "you" and "your") means the person or organisation that exercises rights under this
licence, together with every organisation under common control with it.

2. Grant

Subject to the terms of this licence, the Licensor grants you a
non-exclusive, worldwide, royalty-free, non-transferable licence under
the Licensor's copyrights in the Software to:

  (a) use the Software for Non-Production Use;
  (b) copy the Software;
  (c) change the Software and make works based on it; and
  (d) distribute the Software and works based on it;

in each case for Non-Production Use only and on the conditions of
section 4.

3. Production Use

This licence grants no right to Production Use. Production Use needs a
separate written agreement with the Licensor.

4. Conditions

  (a) Every copy of the Software, or of a work based on it, that you
      distribute must carry this licence unchanged and every copyright
      notice of the Software.
  (b) You may distribute the Software and works based on it under this
      licence only. You may grant no further rights. Each recipient
      receives a licence from the Licensor on these terms.
  (c) A work based on the Software must state clearly that it was changed
      and that it is not the Licensor's release.

5. Patents

The Licensor grants you a licence, under the patent claims the Licensor
can license and that the Software as published by the Licensor would
otherwise infringe, to do what section 2 allows. That patent licence ends
for you on the day you make a written claim that the Software infringes
a patent.

6. Trademarks

This licence grants no right to the names, logos or trademarks of the
Licensor, except to state truthfully where the Software came from.

7. Term and termination

This licence has no end date and does not change to another licence at
any time. Any use outside its terms ends your rights under it at once,
for every version of the Software. If the Licensor gives you written
notice of a breach, and you end the breach within 30 days of that notice,
and it is your first breach, your rights are restored.

8. No warranty

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT ANY WARRANTY, EXPRESS OR
IMPLIED, INCLUDING WARRANTIES OF MERCHANTABILITY, FITNESS FOR A
PARTICULAR PURPOSE, TITLE AND NON-INFRINGEMENT.

9. Limit of liability

TO THE EXTENT THE LAW ALLOWS, THE LICENSOR IS NOT LIABLE FOR ANY DAMAGES
ARISING FROM THIS LICENCE OR FROM THE USE OF THE SOFTWARE, WHATEVER THE
LEGAL THEORY.
```

## 4. What the agent chose, and what a lawyer should check

The human said "do your best", so the agent filled every open point. Each
can be changed by saying so.

| # | Choice | The other option |
|---|---|---|
| LC1 | The Licensor is written as "Solace Professional Services", as the human gave it (H35) | The registered name of the company, if the copyright is held under that name. A licence normally names the legal owner of the copyright |
| LC2 | The name "solace-proxy Non-Production License 1.0" | Any name that is not the name of an existing licence |
| LC3 | A disaster-recovery or standby environment counts as production | Count it as non-production. For a proxy whose purpose is HA and DR that would give away the main use |
| LC4 | Changes and redistribution are allowed, for non-production use and under this licence only | Drop 2(c) and 2(d): read and test only |
| LC5 | A first breach can be cured within 30 days of notice | No cure: any breach ends the rights for good |
| LC6 | A patent licence for what the licence allows, ending on a patent claim against the Software | No patent clause |
| LC7 | "You" includes organisations under common control | The single organisation only |
| LC8 | No governing-law clause, as in the Business Source License, the Apache License and the PolyForm licences | Name the law and the courts of the Licensor's seat |

Still not settled by the text, for a lawyer: a pre-production stage that
carries copied live traffic, a paid proof of concept, a demonstration to an
end customer; and whether the company has a standard evaluation licence
that should be used in place of this text.

The dependencies of the proxy keep their own licences; this text covers
the project's own code only.

## 5. What it costs

- GitHub shows the licence as "Other", and licence scanners flag an unknown
  licence.
- Each customer's legal team reads a text it has not seen before.
- The text has not been tested anywhere. The Business Source License has.
