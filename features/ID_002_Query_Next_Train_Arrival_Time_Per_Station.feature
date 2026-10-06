@ID002 @SprintA
Feature: Query next train arrival time per station
  As a STMate user
  I would like to query the next three scheduled train arrivals in each direction for a station and line
  So that I can plan when to reach the station and which direction to travel.

  Scheduled arrivals use a simulated timetable. Station fixtures and timetable values are fictional; destination names match the metro line terminals.
  Line names use the colour identifiers shared with the metro-status feature.
  Login is required to query scheduled arrivals.

  Only arrivals at or after the query time in the current service period are eligible.
  Service periods include their opening time and exclude their closing time.
  Each direction is ordered independently by full arrival date and time.
  Arrival tables have two destination columns and three arrival slots per column.
  Times are displayed as HH:mm and unused arrival slots remain empty.
  Empty schedules are valid results. Unavailable timetable data is a separate outcome.

  Background:
    Given the metro network contains the following station-line services:
      | station   | line   | destination_1    | destination_2                      |
      | Station A | green  | Honoré-Beaugrand | Angrignon                          |
      | Station B | green  | Honoré-Beaugrand | Angrignon                          |
      | Station B | yellow | Berri-UQAM       | Longueuil-Université-de-Sherbrooke |
    And all query times and scheduled arrival times use the "America/Toronto" timezone
    And the published service periods are:
      | line   | opens_at         | closes_at        |
      | green  | 2026-10-05 05:00 | 2026-10-06 01:00 |
      | yellow | 2026-10-05 05:00 | 2026-10-06 01:00 |
      | green  | 2026-10-06 05:00 | 2026-10-07 01:00 |
      | yellow | 2026-10-06 05:00 | 2026-10-07 01:00 |
    And published timetables are available with no scheduled arrivals unless specified
    And user "John" exists in STMate

  Scenario: ID002_N01 Authorized user queries a single-line station and receives the next three arrivals per direction (Normal Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "Station A" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 10:15 |
      | Honoré-Beaugrand | 2026-10-05 09:58 |
      | Honoré-Beaugrand | 2026-10-05 10:05 |
      | Honoré-Beaugrand | 2026-10-05 10:00 |
      | Honoré-Beaugrand | 2026-10-05 10:10 |
      | Angrignon        | 2026-10-05 10:17 |
      | Angrignon        | 2026-10-05 10:07 |
      | Angrignon        | 2026-10-05 09:59 |
      | Angrignon        | 2026-10-05 10:12 |
      | Angrignon        | 2026-10-05 10:02 |
    When user "John" requests scheduled arrivals for station "Station A" without selecting a line
    Then line "green" is used automatically
    And the returned schedule for station "Station A" on line "green" contains exactly:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 10:00 |
      | Honoré-Beaugrand | 2026-10-05 10:05 |
      | Honoré-Beaugrand | 2026-10-05 10:10 |
      | Angrignon        | 2026-10-05 10:02 |
      | Angrignon        | 2026-10-05 10:07 |
      | Angrignon        | 2026-10-05 10:12 |
    And the displayed arrival table is:
      | Honoré-Beaugrand | Angrignon |
      | 10:00            | 10:02     |
      | 10:05            | 10:07     |
      | 10:10            | 10:12     |

  Scenario: ID002_N02 Authorized user queries an interchange station with a selected line (Normal Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "Station B" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 10:00 |
      | Angrignon        | 2026-10-05 10:02 |
    And the published schedule for station "Station B" on line "yellow" contains:
      | destination                        | arrival_at       |
      | Berri-UQAM                         | 2026-10-05 10:01 |
      | Longueuil-Université-de-Sherbrooke | 2026-10-05 10:03 |
    When user "John" requests scheduled arrivals for station "Station B" on line "yellow"
    Then the returned schedule for station "Station B" on line "yellow" contains exactly:
      | destination                        | arrival_at       |
      | Berri-UQAM                         | 2026-10-05 10:01 |
      | Longueuil-Université-de-Sherbrooke | 2026-10-05 10:03 |
    And the displayed arrival table is:
      | Berri-UQAM | Longueuil-Université-de-Sherbrooke |
      | 10:01      | 10:03                            |
      |            |                                  |
      |            |                                  |

  Scenario: ID002_A01 Request arrivals at an interchange without selecting a line (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    When user "John" requests scheduled arrivals for station "Station B" without selecting a line
    Then the available lines for station "Station B" are exactly:
      | line   |
      | green  |
      | yellow |
    And line selection is required before scheduled arrivals are returned
    And no arrival table is displayed
    And the result is not an error or an empty-schedule result

  Scenario: ID002_A02 Return fewer than three arrivals without using the next service period (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "Station A" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 10:01 |
      | Honoré-Beaugrand | 2026-10-06 05:05 |
      | Angrignon        | 2026-10-05 10:09 |
      | Angrignon        | 2026-10-06 05:10 |
      | Angrignon        | 2026-10-05 10:04 |
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the returned schedule for station "Station A" on line "green" contains exactly:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 10:01 |
      | Angrignon        | 2026-10-05 10:04 |
      | Angrignon        | 2026-10-05 10:09 |
    And the displayed arrival table is:
      | Honoré-Beaugrand | Angrignon |
      | 10:01            | 10:04     |
      |                  | 10:09     |
      |                  |           |

  Scenario Outline: ID002_A03 Return an empty schedule for one direction (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "Station A" on line "green" contains:
      | destination          | arrival_at       |
      | <empty_destination>  | 2026-10-05 09:55 |
      | <active_destination> | 2026-10-05 10:06 |
      | <active_destination> | 2026-10-05 10:01 |
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the returned schedule for station "Station A" on line "green" contains exactly:
      | destination          | arrival_at       |
      | <active_destination> | 2026-10-05 10:01 |
      | <active_destination> | 2026-10-05 10:06 |
    And the returned schedule for destination "<empty_destination>" is empty
    And "No trains scheduled" is displayed for destination "<empty_destination>"
    And scheduled times "10:01" and "10:06" are displayed in order for destination "<active_destination>"
    And the remaining arrival slot for destination "<active_destination>" is empty
    And the request succeeds without an error

    Examples:
      | empty_destination | active_destination |
      | Honoré-Beaugrand  | Angrignon          |
      | Angrignon         | Honoré-Beaugrand   |

  Scenario: ID002_A04 Return two empty schedules during open service (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "Station A" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 09:50 |
      | Angrignon        | 2026-10-05 09:55 |
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the returned schedule for destination "Honoré-Beaugrand" is empty
    And the returned schedule for destination "Angrignon" is empty
    And "No trains scheduled" is displayed for station "Station A" on line "green"
    And no arrival times are displayed
    And the request succeeds without an error

  Scenario Outline: ID002_A05 Return empty schedules while service is closed (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "<query_time>"
    And the published schedule for station "Station A" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 05:05 |
      | Angrignon        | 2026-10-05 05:10 |
      | Honoré-Beaugrand | 2026-10-06 05:05 |
      | Angrignon        | 2026-10-06 05:10 |
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the returned schedule for destination "Honoré-Beaugrand" is empty
    And the returned schedule for destination "Angrignon" is empty
    And "No trains scheduled" is displayed for station "Station A" on line "green"
    And no arrival times are displayed
    And the request succeeds without an error

    Examples:
      | query_time       |
      | 2026-10-05 04:59 |
      | 2026-10-06 01:00 |
      | 2026-10-06 02:00 |

  Scenario: ID002_A06 Order arrivals across midnight within the same service period (Alternate Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 23:58"
    And the published schedule for station "Station A" on line "green" contains:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-06 00:14 |
      | Honoré-Beaugrand | 2026-10-05 23:55 |
      | Honoré-Beaugrand | 2026-10-06 00:04 |
      | Honoré-Beaugrand | 2026-10-05 23:59 |
      | Honoré-Beaugrand | 2026-10-06 00:09 |
      | Angrignon        | 2026-10-06 00:16 |
      | Angrignon        | 2026-10-06 00:11 |
      | Angrignon        | 2026-10-06 00:01 |
      | Angrignon        | 2026-10-06 00:06 |
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the returned schedule for station "Station A" on line "green" contains exactly:
      | destination      | arrival_at       |
      | Honoré-Beaugrand | 2026-10-05 23:59 |
      | Honoré-Beaugrand | 2026-10-06 00:04 |
      | Honoré-Beaugrand | 2026-10-06 00:09 |
      | Angrignon        | 2026-10-06 00:01 |
      | Angrignon        | 2026-10-06 00:06 |
      | Angrignon        | 2026-10-06 00:11 |
    And the displayed arrival table is:
      | Honoré-Beaugrand | Angrignon |
      | 23:59            | 00:01     |
      | 00:04            | 00:06     |
      | 00:09            | 00:11     |

  Scenario: ID002_E01 Reject a request for an unknown station (Error Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    When user "John" requests scheduled arrivals for station "Station X" without selecting a line
    Then the request is rejected with message "Unknown station"
    And no scheduled arrivals are returned
    And no arrival table is displayed

  Scenario Outline: ID002_E02 Reject a line that does not serve the requested station (Error Flow)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    When user "John" requests scheduled arrivals for station "Station A" on line "<line>"
    Then the request is rejected with message "Line does not serve this station"
    And no scheduled arrivals are returned
    And no arrival table is displayed

    Examples:
      | line    |
      | yellow  |
      | unknown |

  Scenario: ID002_D01 Distinguish unavailable timetable data from an empty schedule (Data Unavailable)
    Given user "John" is logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published timetable for station "Station A" on line "green" is unavailable
    When user "John" requests scheduled arrivals for station "Station A" on line "green"
    Then the result indicates that schedule information is unavailable
    And "Schedule information unavailable" is displayed
    And no scheduled arrival times are returned
    And no arrival table is displayed
    And "No trains scheduled" is not displayed

  Scenario Outline: ID002_E03 Unauthorized user queries scheduled arrivals (Error Flow)
    Given user "John" is not logged in to STMate
    And the query time is "2026-10-05 10:00"
    And the published schedule for station "<station>" on line "<line>" contains:
      | destination   | arrival_at       |
      | <destination> | 2026-10-05 10:05 |
    When user "John" requests scheduled arrivals for station "<station>" on line "<line>"
    Then the request is rejected with message "Then the request is rejected with message "Unauthorized request for unauthenticated user."
    And no scheduled arrivals are returned
    And no arrival table is displayed

    Examples:
      | station   | line   | destination      |
      | Station A | green  | Honoré-Beaugrand |
      | Station B | yellow | Berri-UQAM       |
