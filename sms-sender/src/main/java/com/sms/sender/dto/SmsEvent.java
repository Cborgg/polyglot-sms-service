package com.sms.sender.dto;

import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class SmsEvent {
    private String messageId;
    private String userId;
    private String phoneNumber;
    private String message;
    private String status;
    private Long timestamp;
    private String vendorResponse;
}