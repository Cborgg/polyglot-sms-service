package com.sms.sender.service;

import com.sms.sender.dto.SmsRequest;
import com.sms.sender.dto.SmsResponse;

public interface SmsService {
    SmsResponse sendSms(SmsRequest request);
}