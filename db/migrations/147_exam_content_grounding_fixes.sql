-- Content-grounding cleanup pass across M01, M02, M04, M05, M09, M10.
-- Found during a full cross-check of every module's live "Exam Question
-- Bank" against the client's source PDFs. These are all either leaked
-- editorial/extraction artifacts that leaked into user-visible text, or
-- confirmed wrong-answer-keys.
--
-- M13's two apparent "fabricated option" rows turned out, on closer look,
-- to be genuine matches to a second duplicate-stem source question, so no
-- fix was needed there.
--
-- M11 is deliberately NOT included: the sample audit found a 54%
-- "contradicted" rate there, but a full re-check found the only source PDF
-- with any correctness marking ("Highlighted_Answers") always highlights
-- the first listed option regardless of truth (confirmed against the
-- rendered PDF pages, not just the text extraction) -- it's not usable as
-- an answer key. Applying a fix against it would have overwritten
-- currently-correct DB answers with wrong ones, so M11's answer keys are
-- left untouched pending a trustworthy source or manual SME review. (The
-- same audit also found ~18 unrelated M11 rows with corrupted option text
-- -- split across array entries, or carrying leaked "[base=...]" rendering
-- artifacts -- also left alone, since fixing those needs the real source
-- text, not just a correct-flag flip.)
--
-- questions table has no updated_at column (see 001_init.sql), so these
-- UPDATEs only touch text/options.

-- ─── M01: PDF page-footer artifact stuck onto a question stem ───────────
-- Row's text had "— 30 — Module 1 — exam practice Part-66 (common)"
-- appended by a bad PDF extraction. A second DB row already has the clean
-- version of this same question (the source legitimately repeats it in
-- both the topic bank and the mock exam) — using that as the known-clean
-- text.
UPDATE questions SET
    text = 'The area of a circle of diameter 20 mm is:'
WHERE id = '3e16be11-7c6e-4f51-8260-e28a09bba6d9';

-- ─── M02: internal editorial annotation leaked into a distractor's text ──
-- Source Q396 marks this option wrong but its own extracted text literally
-- read "✘ the figure allowed for when calculating power gain. (marked
-- correct in the original — wrong)" — that whole thing is the source
-- document's own correction annotation, not real answer text. Stripping it
-- down to the real distractor wording; the correct flag (false) already
-- matched the source and is unchanged.
UPDATE questions SET
    options = '[{"id": "a", "text": "allowable loss.", "correct": true}, {"id": "b", "text": "the figure allowed for when calculating power gain.", "correct": false}, {"id": "c", "text": "the maximum cable run allowed in the system.", "correct": false}]'::jsonb
WHERE id = '01b216d8-5bc2-4a12-9288-af6fce2ce40a';

-- ─── M04: question stem missing its first sentence ───────────────────────
-- Source Q177 is a two-sentence stem; only the second sentence survived
-- into the DB ("kilohms. What is the amplifier gain?"). Restoring the full
-- text from source; options/correct answer were already right.
UPDATE questions SET
    text = 'The input resistance to an inverting op-amp is 100 Ohms. The feedback resistance is 100 kilohms. What is the amplifier gain?'
WHERE id = '3c7c7acd-a663-43d4-8793-0559cdaaa7a9';

-- ─── M05: 16 rows with leaked "← corrected answer" / editorial markup ───
-- These all come from a source file that documents its own answer-key
-- corrections inline (e.g. "← corrected answer" meaning the import process
-- copied that annotation straight into the option text instead of just
-- using it to set the correct flag). The correct flags already match the
-- source's corrected key in every case below — only the visible text needs
-- cleaning.
UPDATE questions SET options = '[{"id": "a", "text": "It cannot be modified in flight", "correct": false}, {"id": "b", "text": "by the pilot.", "correct": true}, {"id": "c", "text": "automatically by the DADC.", "correct": false}]'::jsonb
WHERE id = '01ba5e1b-083b-4fa9-a476-6e6c612e5b89';

UPDATE questions SET options = '[{"id": "a", "text": "whose relative precision are accurate.", "correct": true}, {"id": "b", "text": "whose precision are not accurate.", "correct": false}, {"id": "c", "text": "whose precision are accurate.", "correct": false}]'::jsonb
WHERE id = '23fb09fb-b518-4260-87d9-6eca7fdf86f1';

UPDATE questions SET options = '[{"id": "a", "text": "Make the total number of 1 bits in the complete word odd.", "correct": true}, {"id": "b", "text": "Make the total number of 1 bits even.", "correct": false}, {"id": "c", "text": "Correct every corrupted data bit automatically.", "correct": false}]'::jsonb
WHERE id = '2c2e1676-39d5-4316-8bc1-17344e565652';

UPDATE questions SET options = '[{"id": "a", "text": "either of the above.", "correct": false}, {"id": "b", "text": "right (captain) and left (co-pilot).", "correct": false}, {"id": "c", "text": "left (captain) and right (co-pilot).", "correct": true}]'::jsonb
WHERE id = '4ea94c1d-e997-49d9-a995-6fa60126f279';

-- cbed047a: source line 1046 ("a strobe light. modulating the frequency of
-- a filament beam.") is two separate distractors run together by the PDF
-- extraction — every sibling question in this bank (e.g. #211, #212) has
-- exactly 3 one-line options, so this is a known extraction artifact, not
-- an actual 2-option question. Splitting it into its two original options;
-- line 1047's "Why: ..." sentence is the answer-key's own explanatory note
-- (explaining why "a strobe light" is wrong), not a real option, so it's
-- dropped rather than kept as fake option text.
UPDATE questions SET
    options = '[{"id": "a", "text": "modulating the frequency of a laser beam.", "correct": true}, {"id": "b", "text": "a strobe light.", "correct": false}, {"id": "c", "text": "modulating the frequency of a filament beam.", "correct": false}]'::jsonb
WHERE id = 'cbed047a-efa2-4716-98b9-1a73f99c465c';

UPDATE questions SET options = '[{"id": "a", "text": "Power-up self test.", "correct": false}, {"id": "b", "text": "For in-flight monitoring.", "correct": true}, {"id": "c", "text": "To check the performance of the LRU.", "correct": false}]'::jsonb
WHERE id = '54e48712-80ba-4609-8d0f-bd3834ff5b4d';

UPDATE questions SET options = '[{"id": "a", "text": "ensure all static wicks are in place.", "correct": false}, {"id": "b", "text": "periodically check bonding leads for condition.", "correct": true}, {"id": "c", "text": "transmit on all radio frequencies to determine which frequencies are causing the interference.", "correct": false}]'::jsonb
WHERE id = '574eafa6-7d35-402b-b9d1-5b92b5b410de';

UPDATE questions SET options = '[{"id": "a", "text": "two values of resistors whose precision is not important..", "correct": false}, {"id": "b", "text": "two values of precision resistors.", "correct": true}, {"id": "c", "text": "resistors whose values are logarithmic.", "correct": false}]'::jsonb
WHERE id = '59d552b1-9684-41de-bd29-1a327acc0803';

UPDATE questions SET options = '[{"id": "a", "text": "4*7 or a 9*5 rolling end display.", "correct": false}, {"id": "b", "text": "5*9 or a 4*7 rolling end display.", "correct": false}, {"id": "c", "text": "4*7 or a 5*7 rolling end display.", "correct": true}]'::jsonb
WHERE id = '5f069c6f-95b2-488d-8ed7-b7957fb09d35';

UPDATE questions SET options = '[{"id": "a", "text": "flight director bars, autoland, compass rose, altitude.", "correct": false}, {"id": "b", "text": "decision height, autoland, rad alt , altitude.", "correct": false}, {"id": "c", "text": "flight director bars, autoland, altitude, range to altitude, decision height.", "correct": true}]'::jsonb
WHERE id = '7d2a18a2-6834-43b9-8ecc-e26a566a03f9';

UPDATE questions SET options = '[{"id": "a", "text": "longitudinal axis of the core and the outer angle.", "correct": false}, {"id": "b", "text": "longitudinal axis of the core and the inner angle.", "correct": false}, {"id": "c", "text": "the two outer angles.", "correct": true}]'::jsonb
WHERE id = '82a83acb-fc6c-4dcd-8645-2db45de80440';

UPDATE questions SET options = '[{"id": "a", "text": "take off and landings only.", "correct": false}, {"id": "b", "text": "any flight phase.", "correct": true}, {"id": "c", "text": "cruise.", "correct": false}]'::jsonb
WHERE id = 'b5d2555d-aea6-43a4-b33b-38edc0b0157e';

UPDATE questions SET options = '[{"id": "a", "text": "resistance between skin and strap end plug is less than 10 megohms.", "correct": true}, {"id": "b", "text": "resistance between skin and strap end plug is more than 1 megohms.", "correct": false}, {"id": "c", "text": "resistance between strap and strap end plug is less than 1 megohms.", "correct": false}]'::jsonb
WHERE id = 'bc7f5bf9-3d8b-4404-84e5-a49cd60da914';

UPDATE questions SET options = '[{"id": "a", "text": "corrosion of the conductor", "correct": false}, {"id": "b", "text": "arcing of high voltage signals.", "correct": false}, {"id": "c", "text": "standing waves.", "correct": true}]'::jsonb
WHERE id = 'd4b1837d-579b-4a73-8830-4bc4d013b76a';

UPDATE questions SET options = '[{"id": "a", "text": "end to end coupling.", "correct": false}, {"id": "b", "text": "lens connector.", "correct": false}, {"id": "c", "text": "end fire coupling.", "correct": true}]'::jsonb
WHERE id = 'ea41bd99-fcd9-474b-91e6-0a4383ed7552';

UPDATE questions SET options = '[{"id": "a", "text": "Lower frequency range.", "correct": false}, {"id": "b", "text": "Lower intensity.", "correct": false}, {"id": "c", "text": "Higher bandwidth.", "correct": true}]'::jsonb
WHERE id = 'fdf5b62d-0737-4058-b4b2-391d7995e817';

-- ─── M09: 3 wrong-answer-key questions + 1 truncated-options question ───
-- "The ear is used to detect." — source (CAP 715 Ch.2) marks "acceleration"
-- correct; DB had "neither acceleration or speed" marked correct.
UPDATE questions SET
    options = '[{"id": "a", "text": "speed.", "correct": false}, {"id": "b", "text": "neither acceleration or speed.", "correct": false}, {"id": "c", "text": "acceleration.", "correct": true}]'::jsonb
WHERE id = 'ab755165-f743-43f4-aa41-6541e4c31dd8';

-- "Which type of memory is most susceptible to interference..." — source
-- marks "Short term" correct; DB had "Ultra short term" marked correct.
UPDATE questions SET
    options = '[{"id": "a", "text": "Long term.", "correct": false}, {"id": "b", "text": "Ultra short term.", "correct": false}, {"id": "c", "text": "Short term.", "correct": true}]'::jsonb
WHERE id = 'f0e81ff1-fd41-41a3-be8f-b559f5862c6c';

-- "Long shift work will." — source consistently marks the plain "decrease
-- your diagnostic and maintenance ability" correct (not the "...but then
-- you get used to it" distractor, which the source treats as a wrong
-- answer precisely because it's reassuring/incorrect).
UPDATE questions SET
    options = '[{"id": "a", "text": "increase your diagnostic and maintenance ability.", "correct": false}, {"id": "b", "text": "initially decrease your diagnostic and maintenance ability but then you will get used to it.", "correct": false}, {"id": "c", "text": "decrease your diagnostic and maintenance ability.", "correct": true}]'::jsonb
WHERE id = 'f7349296-c73c-4ce5-b664-dd9eae5e8787';

-- "A good shift handover should include details of." — all three options
-- were truncated mid-sentence on import; restoring full text from source
-- (Question 216 / source question 2). Correct answer (option c) unchanged.
UPDATE questions SET
    options = '[{"id": "a", "text": "tasks that have been completed; persons who carried out the tasks; tasks to be carried out and general company and technical information.", "correct": false}, {"id": "b", "text": "tasks that have been completed; tasks in progress, their status, any problems encountered etc.; tasks to be carried out and tools required to carry out the tasks.", "correct": false}, {"id": "c", "text": "tasks that have been completed; tasks in progress, their status, any problems encountered etc.; tasks to be carried out and general company and technical information.", "correct": true}]'::jsonb
WHERE id = 'f7409b1a-6c37-4938-9940-58844e24756b';

-- ─── M10: 10 rows with leaked "[REVIEWED ...]" / "[CLOSEST INTENDED ...]" ──
-- review-markup fragments baked into option text during import. Stripping
-- the bracketed annotation suffix in each case; correct flags unchanged
-- (they already matched the source's review verdict).
UPDATE questions SET options = '[{"id": "a", "text": "issued from the tech log prior to the flight.", "correct": false}, {"id": "b", "text": "an international parts release document issued by approved organisations.", "correct": true}, {"id": "c", "text": "used to return or release unserviceable components from the aircraft.", "correct": false}]'::jsonb
WHERE id = '181b720c-04e3-422d-8c8a-7ad5c990adc9';

UPDATE questions SET options = '[{"id": "a", "text": "2 yrs or 1 yr if qualified in another profession.", "correct": false}, {"id": "b", "text": "3 yrs or 2 yrs if qualified in another profession.", "correct": true}, {"id": "c", "text": "5 yrs or 3 yrs if trained by 147 company.", "correct": false}]'::jsonb
WHERE id = '1e6af534-14f0-4117-8825-3daa5094c513';

UPDATE questions SET options = '[{"id": "a", "text": "certify minor line tasks which he has done himself and for which he has approval.", "correct": true}, {"id": "b", "text": "certify minor line tasks which he or other line mechanics have done and for which he has approval.", "correct": false}, {"id": "c", "text": "certify line maintenance checks.", "correct": false}]'::jsonb
WHERE id = '61061155-3fab-4913-91de-1b524fbff75c';

UPDATE questions SET options = '[{"id": "a", "text": "Minor Scheduled Line Maintenance tasks on turbine engined helicopters.", "correct": false}, {"id": "b", "text": "Minor Scheduled Line Maintenance tasks on turbine engined aircraft.", "correct": true}, {"id": "c", "text": "Minor Scheduled Line Maintenance tasks on piston engined aircraft.", "correct": false}]'::jsonb
WHERE id = '8a23dc03-bb76-4078-bb19-621a609f8101';

UPDATE questions SET options = '[{"id": "a", "text": "Min deg of safety that must be assured by a system", "correct": false}, {"id": "b", "text": "Hazard identification and safety risk", "correct": false}, {"id": "c", "text": "Integrated set of requirements and activity aimed at improving safety", "correct": true}]'::jsonb
WHERE id = '960ad5be-dc55-4fd2-bf50-88a1a7d8c3bd';

UPDATE questions SET options = '[{"id": "a", "text": "not sign anything, there are no certification rights offered by the license alone.", "correct": true}, {"id": "b", "text": "sign the CRS.", "correct": false}, {"id": "c", "text": "sign the CRS, as the license implies the rights of certification.", "correct": false}]'::jsonb
WHERE id = '9ca25b4a-99ea-4491-96c4-7319b9fa48bf';

UPDATE questions SET options = '[{"id": "a", "text": "Safety instument to improve safety", "correct": false}, {"id": "b", "text": "IT is related to SSP", "correct": false}, {"id": "c", "text": "Both", "correct": true}]'::jsonb
WHERE id = 'ab0b8ae6-eb9c-4167-a7f4-995b2fb2078d';

UPDATE questions SET options = '[{"id": "a", "text": "for any aircraft providing it is on its schedule of approval.", "correct": false}, {"id": "b", "text": "only if it holds a Part-M or Part-145 approval also.", "correct": false}, {"id": "c", "text": "only for the aircraft that it has produced.", "correct": true}]'::jsonb
WHERE id = 'c7f84c5c-51fc-4b7a-9065-d317c07bef60';

-- Option (c) was independently truncated (missing its final word, no bracket
-- markup involved). Option (b) uses the identical parallel construction
-- ("...will not need to be altered") swapping which element is exempted, so
-- completing (c) the same way is a safe within-question completion, not new
-- content.
UPDATE questions SET options = '[{"id": "a", "text": "the aircraft itself, the maintenance procedures and the operational procedures.", "correct": true}, {"id": "b", "text": "the maintennace procedures and the operational procedures, but the aircraft will not need to be altered", "correct": false}, {"id": "c", "text": "the aircraft itself and the operational procedures, but the maintenance procedures will not need to be altered", "correct": false}]'::jsonb
WHERE id = 'd8a34f39-7f9a-4315-acc7-e182af4ae0fb';

UPDATE questions SET options = '[{"id": "a", "text": "the aircraft design, MEL, and AMS.", "correct": false}, {"id": "b", "text": "the MEL, AMS and engineer training programme.", "correct": false}, {"id": "c", "text": "the aircraft design, MEL, AMS and engineer training programme.", "correct": true}]'::jsonb
WHERE id = 'e8700caa-443f-4c16-907d-277962185c4c';
