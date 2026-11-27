COUNT_DELIVERIES_TOOL = {
    "type": "function",
    "function": {
        "name": "count_deliveries",
        "description": (
            "Count deliveries in the current HookFlow environment. "
            "Use this when the user asks how many deliveries exist, "
            "or how many deliveries have a particular status."
        ),
        "parameters": {
            "type": "object",
            "properties": {
                "status": {
                    "type": "string",
                    "enum": [
                        "",
                        "pending",
                        "processing",
                        "success",
                        "failed",
                    ],
                    "description": (
                        "Delivery status to filter by. "
                        "Use an empty string to count all deliveries."
                    ),
                }
            },
            "required": ["status"],
            "additionalProperties": False,
        },
    },
}

LIST_DELIVERIES_TOOL = {
    "type": "function",
    "function": {
        "name": "list_deliveries",
        "description": (
            "List deliveries in the current HookFlow environment. "
            "Use this when the user asks to find, see, show, or list deliveries. "
            "When the user asks for the latest failed delivery, use status='failed' "
            "and limit=1. Results are ordered by newest first. "
            "Supports filtering by status and pagination. "
            "Do not use this tool just to count deliveries."
        ),
        "parameters": {
            "type": "object",
            "properties": {
                "status": {
                    "type": "string",
                    "enum": ["", "pending", "processing", "success", "failed"],
                    "description": (
                        "Filter by delivery status, or use an empty string "
                        "to include all statuses."
                    ),
                },
                "limit": {
                    "type": "integer",
                    "minimum": 1,
                    "maximum": 100,
                    "description": "Maximum number of deliveries to return.",
                },
                "offset": {
                    "type": "integer",
                    "minimum": 0,
                    "description": (
                        "Number of matching deliveries to skip for pagination."
                    ),
                },
            },
            "required": ["status", "limit", "offset"],
            "additionalProperties": False,
        },
    },
}


GET_DELIVERY_DETAILS_TOOL = {
    "type": "function",
    "function": {
        "name": "get_delivery_details",
        "description": (
            "Get detailed information about a specific webhook delivery. "
            "Use this when the user asks about one delivery by its ID."
        ),
        "parameters": {
            "type": "object",
            "properties": {
                "delivery_id": {
                    "type": "string",
                    "description": "The ID of the delivery to inspect.",
                }
            },
            "required": ["delivery_id"],
            "additionalProperties": False,
        },
    },
}


GET_DELIVERY_ATTEMPTS_TOOL = {
    "type": "function",
    "function": {
        "name": "get_delivery_attempts",
        "description": (
            "Get the attempt history for a specific webhook delivery, "
            "including retry attempts and their outcomes."
        ),
        "parameters": {
            "type": "object",
            "properties": {
                "delivery_id": {
                    "type": "string",
                    "description": "The delivery ID to inspect.",
                }
            },
            "required": ["delivery_id"],
            "additionalProperties": False,
        },
    },
}
