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
    And "Stop E" is a recognized stop with no connection to these services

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

  Scenario: The destination is the origin (Alternate Flow)

  Scenario: Require both journey endpoints (Error Flow)
