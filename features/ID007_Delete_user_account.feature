@ID007 @SprintB

Feature: Delete user account from STMate system
    As a registered STMate user
    I would like to delete my user account
    So that I am no longer a registered STMate user

    Background:
        Given the following users exist in the STMate system:
            | username | email                     | password      |
            | CXS      | cheng.xiaoshi@shiguang.ps | whenILink0415 |
            | LG       | lu.guang@shiguang.ps      | tillIClick1024|

    Scenario Outline: Successfully delete user account of a registered, logged in account (Normal Flow)
        Given user <username> is logged in to STMate
        When user attempts to delete their account
        And user confirms <choice> in the delete confirmation dialogue
        Then the system succeeds with the message <message>
        And the user account is successfully deleted

        Examples:
            | username | choice | message                           |
            | CXS      | yes    | Account was successfully deleted! |
            | LG       | YES    | Account was successfully deleted! |


    Scenario Outline: Successfully cancel deletion of a registered, logged in account (Alternate Flow)
        Given user <username> is logged in to STMate
        When user attempts to delete their account
        And user confirms <choice> in the delete confirmation dialogue
        Then the system succeeds with the message <message>
        And the user account is not deleted

        Examples:
            | username | choice | message                     |
            | CXS      | cancel | Account deletion cancelled. |
            | LG       | CANCEL | Account deletion cancelled. |



    Scenarion Outline: Logged in, registered user tries to delete account with invalid confirmation choice (Error Flow)
        Given user <username> is logged in to STMate
        When user attempts to delete their account
        And user confirms <choice> in the delete confirmation dialogue
        Then the error <error> shall be raised
        And the user account is not deleted

        Examples:
            | username | choice          | error                                      |
            | CXS      | yuhhhh          | Argument not recognized. Please try again. |
            | CXS      | yes no maybe so | Argument not recognized. Please try again. |
            | LG       | idk tbh         | Argument not recognized. Please try again. |
            | LG       | cancelled       | Argument not recognized. Please try again. |



    Scenario: Unauthorized user tries to delete account (Error Flow)
        Given user is not logged in to STMate
        When user attempts to delete their account
        Then the error "Unauthorized request for unauthenticated user." shall be raised