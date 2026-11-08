@ID029 @draft
Feature: Plan a transit route
  As a transit rider
  I want to plan a route from my origin to my destination
  So that I know how to reach my destination using public transit.

  Background:
    Given the following transit services are available for route planning:
      | service | origin | destination |
      | Route 1 | Stop A | Stop B      |
      | Route 1 | Stop B | Stop C      |
      | Route 2 | Stop C | Stop D      |
    And these transit services operate in both directions
    And "Stop E" is a recognized stop with no connection to these services
    And a rider is logged in to STMate

  Scenario: Plan a direct journey (Normal Flow)
    When a rider plans a transit route from "Stop A" to "Stop C"
    Then the journey starts at "Stop A" and ends at "Stop C"
    And the journey contains the following transit legs in order:
      | service | origin | destination |
      | Route 1 | Stop A | Stop C      |
    And the journey requires 0 transfers

  Scenario: Plan a journey requiring a transfer (Alternate Flow)
    When a rider plans a transit route from "Stop A" to "Stop D"
    Then the journey starts at "Stop A" and ends at "Stop D"
    And the journey contains the following transit legs in order:
      | service | origin | destination |
      | Route 1 | Stop A | Stop C      |
      | Route 2 | Stop C | Stop D      |
    And the journey requires 1 transfer

  Scenario Outline: Reject an unrecognized stop (Error Flow)
    When a rider plans a transit route from "<origin>" to "<destination>"
    Then the rider is informed that "<unknown>" is not a recognized stop
    And no journey is returned

    Examples:
      | origin       | destination  | unknown      |
      | Unknown stop | Stop C       | Unknown stop |
      | Stop A       | Unknown stop | Unknown stop |

  Scenario: No transit connection exists (Alternate Flow)
    When a rider plans a transit route from "Stop A" to "Stop E"
    Then the rider is informed that no transit connection exists between "Stop A" and "Stop E"
    And no journey is returned

  Scenario: The destination is the origin (Alternate Flow)
    When a rider plans a transit route from "Stop A" to "Stop A"
    Then the rider is informed that they are already at their destination
    And no journey is returned

  Scenario Outline: Require both journey endpoints (Error Flow)
    When a rider plans a transit route from "<origin>" to "<destination>"
    Then the rider is informed that both an origin and a destination are required
    And no journey is returned

    Examples:
      | origin | destination |
      |        | Stop C      |
      | Stop A |             |
      |        |             |

  Scenario: Plan a journey requiring multiple transfers (Alternate Flow)
    Given the following additional transit services are available for route planning:
      | service | origin | destination |
      | Route 3 | Stop D | Stop F      |
    When a rider plans a transit route from "Stop A" to "Stop F"
    Then the journey starts at "Stop A" and ends at "Stop F"
    And the journey contains the following transit legs in order:
      | service | origin | destination |
      | Route 1 | Stop A | Stop C      |
      | Route 2 | Stop C | Stop D      |
      | Route 3 | Stop D | Stop F      |
    And the journey requires 2 transfers

  Scenario: Plan a journey in the reverse direction (Alternate Flow)
    When a rider plans a transit route from "Stop C" to "Stop A"
    Then the journey starts at "Stop C" and ends at "Stop A"
    And the journey contains the following transit legs in order:
      | service | origin | destination |
      | Route 1 | Stop C | Stop A      |
    And the journey requires 0 transfers

  Scenario: Reject a route request from an unauthenticated rider (Error Flow)
    Given the rider is not logged in to STMate
    When a rider plans a transit route from "Stop A" to "Stop C"
    Then the rider is informed that they must log in to plan a transit route
    And no journey is returned
