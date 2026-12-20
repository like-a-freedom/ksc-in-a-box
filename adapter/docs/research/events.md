# Event history and polling in KSC 17

## Documented

[CreateEventProcessing2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00548_a33ce0b88f4d88bfa59250be96e37c4dc.html) creates a filtered and ordered collection. [GetRecordRange](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00547_a519ff2c395fd84b7eb46f6e4a93c2c92.html) reads positions within it. Release, idle expiry or session closure destroys the iterator.

[Event attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00139.html) distinguish publication time, registration time and a 64-bit event_db_id. [Event filters](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00140.html) show a greater-than comparison on event_db_id, a maximum result count (`EVP_MAX_EVENTS_COUNT`), virtual-server inclusion (`EVP_INCLUDE_VS`, **true by default**) and event-class flags (`EVP_INCL_GNRL_EVENTS` and `EVP_INCL_TASK_STATES`, both **false by default**).

[Polling guidance](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00476.html) ties subscriptions to the connection owner and specifies a server-provided polling period. It says to retrieve until true. [Retrieve](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00539_a537f13ebc7e2d6968c774c6cda4a7ee0.html) says true means more events remain. Its listed top-level fields omit the historical database identifier.

## Inferred and unknown

Do not infer a lost event from an ID gap, a complete history from a successful poll or an exact correspondence between notifications and stored events. Advancing an `event_db_id` watermark requires strictly ascending order by `event_db_id` and confirmation that `EVP_MAX_EVENTS_COUNT` applies after sorting rather than before. Concurrent database transactions near the head of the log may allocate IDs out of commit order, so advancing past `N+1` while `N` is still uncommitted can permanently skip `N` without an overlap window. No live observations. Verify `EVP_INCLUDE_VS=false`, `EVP_INCL_GNRL_EVENTS`, `EVP_INCL_TASK_STATES`, ordering by ID, cap-vs-sort behavior, late commits, filtered and deleted records, changed permissions, source restoration and expiry. Exercise empty, single-batch and multi-batch subscriptions under bounded polling before interpreting the Boolean. Check whether each notification type can be reconciled with history.
