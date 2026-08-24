import { NgZone } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { appConfig } from './app.config';

describe('motorius app bootstrap config', () => {
  it('uses the zoneless change-detection scheduler', () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });

    expect(TestBed.inject(NgZone).constructor.name).toBe('NoopNgZone');
  });
});
