Feature: Place an order

  Scenario: Successful order placement
    Given a user "u1" exists
    When I place an order for user "u1"
    Then the order should be created successfully
